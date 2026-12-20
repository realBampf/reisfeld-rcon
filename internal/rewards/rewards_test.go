package rewards

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

var testNow = time.Date(2026, 10, 31, 7, 0, 0, 0, time.UTC)

func testStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "rewards.db"), "test-server")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func jobsByPlayer(t *testing.T, store *Store) map[string]Job {
	t.Helper()
	jobs, err := store.Jobs()
	if err != nil {
		t.Fatal(err)
	}
	result := map[string]Job{}
	for _, job := range jobs {
		result[job.PlayerID] = job
	}
	return result
}

func TestDepartureDoesNotBlockOthersAndCheckpointSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rewards.db")
	store, err := Open(path, "server")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Observe("map", 2, 3, true, []string{"A", "B"}, testNow); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Observe("map", 1, 3, true, []string{"A"}, testNow.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = Open(path, "server")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	// B returned but lost continuous attendance; C joined before the threshold.
	queued, err := store.Observe("map", 3, 3, true, []string{"A", "B", "C"}, testNow.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if queued != 1 {
		t.Fatalf("queued=%d, want only A", queued)
	}
	if jobs := jobsByPlayer(t, store); len(jobs) != 1 || jobs["A"].Status != "pending" {
		t.Fatalf("jobs=%v", jobs)
	}
}

func TestMismatchDoesNotConsumePhaseEnd(t *testing.T) {
	store := testStore(t)
	store.Observe("map", 1, 2, true, []string{"A"}, testNow)
	if _, err := store.Observe("map", 2, 2, true, []string{"A"}, testNow.Add(time.Second)); err == nil {
		t.Fatal("mismatch accepted")
	}
	if queued, err := store.Observe("map", 2, 2, true, []string{"A", "B"}, testNow.Add(2*time.Second)); err != nil || queued != 1 {
		t.Fatalf("queued=%d err=%v", queued, err)
	}
	if _, err := store.Observe("map", 2, 2, true, []string{"A", "B"}, testNow.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	if jobs := jobsByPlayer(t, store); len(jobs) != 1 {
		t.Fatalf("duplicate jobs: %v", jobs)
	}
}

func TestInvalidIDsAndObservationGapCannotCreateRewards(t *testing.T) {
	store := testStore(t)
	store.Observe("map", 1, 2, true, []string{"A"}, testNow)
	for _, ids := range [][]string{{"A", "A"}, {"A", ""}} {
		if _, err := store.Observe("map", 2, 2, true, ids, testNow.Add(time.Second)); err == nil {
			t.Fatal("invalid IDs accepted")
		}
	}
	if queued, err := store.Observe("map", 2, 2, true, []string{"A", "B"}, testNow.Add(time.Minute)); err != nil || queued != 0 {
		t.Fatalf("gap queued=%d err=%v", queued, err)
	}
}

func TestMapChangeAndPauseDoNotCarryAttendance(t *testing.T) {
	store := testStore(t)
	store.Observe("map1", 1, 2, true, []string{"A"}, testNow)
	if n, err := store.Observe("map2", 2, 2, true, []string{"A", "B"}, testNow.Add(time.Second)); err != nil || n != 0 {
		t.Fatalf("map change granted: %d %v", n, err)
	}
	store.Observe("map2", 1, 2, true, []string{"A"}, testNow.Add(2*time.Second))
	if err := store.Pause(); err != nil {
		t.Fatal(err)
	}
	if n, err := store.Observe("map2", 2, 2, true, []string{"A", "B"}, testNow.Add(3*time.Second)); err != nil || n != 0 {
		t.Fatalf("pause granted: %d %v", n, err)
	}
}

func TestChangingPlayerLimitAcrossRestartCannotCompleteRewardPhase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "limit-change.db")
	store, err := Open(path, "server")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Observe("map", 2, 3, true, []string{"A", "B"}, testNow); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = Open(path, "server")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if queued, err := store.Observe("map", 2, 2, true, []string{"A", "B"}, testNow.Add(time.Second)); err != nil || queued != 0 {
		t.Fatalf("config change granted VIPs: %d %v", queued, err)
	}
	if jobs := jobsByPlayer(t, store); len(jobs) != 0 {
		t.Fatal(jobs)
	}
}

func TestConcurrentEnqueueIsIdempotent(t *testing.T) {
	store := testStore(t)
	var group sync.WaitGroup
	for range 20 {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := store.Enqueue("phase", []string{"A"}, testNow); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	if jobs := jobsByPlayer(t, store); len(jobs) != 1 {
		t.Fatalf("duplicate jobs: %v", jobs)
	}
}

type fakeRCON struct {
	vips        map[string]VIP
	failureID   string
	malformed   bool
	calls       []string
	noticeFails bool
}

func (f *fakeRCON) Execute(command string, body any) (*rcon.Response, error) {
	f.calls = append(f.calls, command)
	if command == "GetServerInformation" {
		if f.malformed {
			return &rcon.Response{StatusCode: 200, ContentBody: map[string]any{"vipPlayers": nil}}, nil
		}
		entries := []VIP{}
		for _, entry := range f.vips {
			entries = append(entries, entry)
		}
		return &rcon.Response{StatusCode: 200, ContentBody: map[string]any{"vipPlayers": entries}}, nil
	}
	values := body.(map[string]string)
	id := values["PlayerId"]
	if command == "AddVip" {
		if id == f.failureID {
			return nil, errors.New("timeout after dispatch")
		}
		comment := values["Comment"]
		f.vips[id] = VIP{ID: id, Comment: &comment}
	}
	if command == "RemoveVip" {
		delete(f.vips, id)
	}
	if command == "MessagePlayer" && f.noticeFails {
		return nil, errors.New("player offline")
	}
	return &rcon.Response{StatusCode: 200}, nil
}

func TestUncertainPlayerDoesNotBlockAnotherAndRestartDoesNotDuplicate(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A", "B"}, testNow)
	client := &fakeRCON{vips: map[string]VIP{}, failureID: "A", noticeFails: true}
	worker := Worker{Store: store, Client: client, Enabled: true, Now: func() time.Time { return testNow }}
	for range 2 {
		_ = worker.Tick(context.Background())
	}
	jobs := jobsByPlayer(t, store)
	if jobs["A"].Status != "review" || jobs["B"].Status != "granted" {
		t.Fatalf("jobs=%v", jobs)
	}
	before := len(client.calls)
	if err := store.RecoverUncertain(); err != nil {
		t.Fatal(err)
	}
	if err := worker.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.calls) != before {
		t.Fatal("restart repeated an uncertain or confirmed grant")
	}
}

func TestMalformedVIPListDefersOnlyItsJob(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A", "B"}, testNow)
	client := &fakeRCON{vips: map[string]VIP{}, malformed: true}
	worker := Worker{Store: store, Client: client, Enabled: true, Now: func() time.Time { return testNow }}
	if err := worker.Tick(context.Background()); err == nil {
		t.Fatal("malformed list accepted")
	}
	client.malformed = false
	if err := worker.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	summary, err := store.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if summary.Counts["pending"] != 1 || summary.Counts["granted"] != 1 {
		t.Fatalf("counts=%v", summary.Counts)
	}
	worker.Now = func() time.Time { return testNow.Add(time.Minute) }
	if err := worker.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.vips) != 2 {
		t.Fatal("deferred player did not recover")
	}
}

func TestExistingAndProtectedVIPsAreNeverTakenOver(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A", "B"}, testNow)
	store.Protect("B", "manual")
	client := &fakeRCON{vips: map[string]VIP{"A": {ID: "A"}}}
	worker := Worker{Store: store, Client: client, Enabled: true, Expire: true, Now: func() time.Time { return testNow }}
	for range 2 {
		if err := worker.Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for _, command := range client.calls {
		if command == "AddVip" || command == "RemoveVip" {
			t.Fatalf("mutated existing VIP: %v", client.calls)
		}
	}
}

func TestExpiryOnlyRemovesOwnedUnprotectedVIP(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A", "B", "C"}, testNow)
	client := &fakeRCON{vips: map[string]VIP{}}
	worker := Worker{Store: store, Client: client, Enabled: true, Expire: true, Now: func() time.Time { return testNow }}
	for range 3 {
		if err := worker.Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	store.Protect("B", "manual extension")
	changed := "manually changed"
	client.vips["C"] = VIP{ID: "C", Comment: &changed}
	worker.Now = func() time.Time { return testNow.Add(25 * time.Hour) }
	for range 3 {
		if err := worker.Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	jobs := jobsByPlayer(t, store)
	if jobs["A"].Status != "expired" || jobs["B"].Status != "skipped" || jobs["C"].Status != "skipped" {
		t.Fatalf("jobs=%v", jobs)
	}
	if _, exists := client.vips["A"]; exists {
		t.Fatal("owned VIP not expired")
	}
	if _, exists := client.vips["B"]; !exists {
		t.Fatal("manual VIP removed")
	}
	if _, exists := client.vips["C"]; !exists {
		t.Fatal("changed VIP removed")
	}
}

func TestCrashAfterDispatchBecomesIndividualReview(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A", "B"}, testNow)
	jobs := jobsByPlayer(t, store)
	store.Transition(jobs["A"].ID, "pending", "dispatching", "", 0, 0)
	if err := store.RecoverUncertain(); err != nil {
		t.Fatal(err)
	}
	jobs = jobsByPlayer(t, store)
	if jobs["A"].Status != "review" || jobs["B"].Status != "pending" {
		t.Fatalf("jobs=%v", jobs)
	}
}

func TestExpiredPendingAndDisabledWorkerNeverGrant(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A"}, testNow.Add(-25*time.Hour))
	client := &fakeRCON{vips: map[string]VIP{}}
	worker := Worker{Store: store, Client: client, Now: func() time.Time { return testNow }}
	worker.Tick(context.Background())
	if len(client.calls) != 0 {
		t.Fatal("disabled worker made RCON calls")
	}
	worker.Enabled = true
	worker.Tick(context.Background())
	if jobsByPlayer(t, store)["A"].Status != "skipped" || len(client.calls) != 0 {
		t.Fatal("stale entitlement granted")
	}
}

func TestCorruptDatabaseAndWrongServerAreRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.db")
	os.WriteFile(path, []byte("broken"), 0600)
	if store, err := Open(path, "server"); err == nil {
		store.Close()
		t.Fatal("corrupt DB accepted")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "broken" {
		t.Fatal("corrupt DB overwritten")
	}
	path = filepath.Join(t.TempDir(), "valid.db")
	store, err := Open(path, "server-A")
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	if store, err = Open(path, "server-B"); err == nil {
		store.Close()
		t.Fatal("cross-server DB accepted")
	}
}

func TestLegacyImportIsAtomicAndIdempotent(t *testing.T) {
	store := testStore(t)
	directory := t.TempDir()
	journal := `{"version":1,"intents":[{"player_id":"A","created_at":"2026-10-31T06:00:00Z","status":"dispatching"},{"player_id":"B","created_at":"2026-10-31T06:00:00Z","status":"prepared"}]}`
	os.WriteFile(filepath.Join(directory, "journal.json"), []byte(journal), 0600)
	if err := store.ImportLegacy(directory); err != nil {
		t.Fatal(err)
	}
	if err := store.ImportLegacy(directory); err != nil {
		t.Fatal(err)
	}
	jobs := jobsByPlayer(t, store)
	if len(jobs) != 2 || jobs["A"].Status != "review" || jobs["B"].Status != "pending" {
		t.Fatalf("jobs=%v", jobs)
	}
	data, _ := os.ReadFile(filepath.Join(directory, "journal.json"))
	if string(data) != journal {
		t.Fatal("legacy file changed")
	}
	brokenStore := testStore(t)
	os.WriteFile(filepath.Join(directory, "rewards.json"), []byte("corrupt"), 0600)
	if err := brokenStore.ImportLegacy(directory); err == nil {
		t.Fatal("corrupt import accepted")
	}
	if jobs := jobsByPlayer(t, brokenStore); len(jobs) != 0 {
		t.Fatal("partial legacy import committed")
	}
}

func TestVIPParserRejectsUnknownAndAcceptsBothKnownShapes(t *testing.T) {
	for _, body := range []any{map[string]any{}, map[string]any{"VipPlayerIds": nil}, map[string]any{"VipPlayerIds": []string{"A", "A"}}, `{"vipPlayers":[{"iD":""}]}`} {
		if _, err := ParseVIPs(body); err == nil {
			t.Fatalf("accepted malformed list: %v", body)
		}
	}
	for _, body := range []any{`{"VipPlayerIds":["A"]}`, map[string]any{"vipPlayers": []VIP{{ID: "A"}}}} {
		ids, err := ParseVIPs(body)
		if err != nil || !reflect.DeepEqual(ids, map[string]VIP{"A": {ID: "A"}}) {
			t.Fatalf("body=%v ids=%v err=%v", body, ids, err)
		}
	}
}

func TestWorkerLockPreventsAnotherOwnerAndHonorsCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "worker.lock")
	unlock, err := Lock(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if release, err := Lock(ctx, path); err == nil {
		release()
		t.Fatal("second owner acquired lock")
	}
	unlock()
	release, err := Lock(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	release()
}

func TestInvalidProtectionBlocksMutationWithoutResettingQueue(t *testing.T) {
	store := testStore(t)
	store.Enqueue("phase", []string{"A"}, testNow)
	path := filepath.Join(t.TempDir(), "protection.json")
	os.WriteFile(path, []byte("broken"), 0600)
	client := &fakeRCON{vips: map[string]VIP{}}
	worker := Worker{Store: store, Client: client, Enabled: true, ProtectionPath: path, Now: func() time.Time { return testNow }}
	if err := worker.Tick(context.Background()); err == nil || !strings.Contains(err.Error(), "protection") {
		t.Fatalf("err=%v", err)
	}
	if len(client.calls) != 0 || jobsByPlayer(t, store)["A"].Status != "pending" {
		t.Fatal("protection failure changed state")
	}
}

func TestDisplayNamesSurviveRenameWithoutChangingIdentity(t *testing.T) {
	store := testStore(t)
	if err := store.Enqueue("phase", []string{"A"}, testNow); err != nil {
		t.Fatal(err)
	}
	if err := store.Protect("A", "Clanmember manuell hinzugefuegt"); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberPlayers(map[string]string{"A": "Alter Name"}); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberPlayers(map[string]string{"A": "Neuer Name", "B": "<script>"}); err != nil {
		t.Fatal(err)
	}
	summary, err := store.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Recent) != 1 || summary.Recent[0].PlayerID != "A" || summary.Recent[0].PlayerName != "Neuer Name" {
		t.Fatalf("jobs=%v", summary.Recent)
	}
	if len(summary.Protected) != 1 || summary.Protected[0].PlayerName != "Neuer Name" || summary.Counts["protected"] != 1 {
		t.Fatalf("protected=%v", summary.Protected)
	}
	if protected, err := store.Protected("A"); err != nil || !protected {
		t.Fatal("name change lost protection")
	}
}
