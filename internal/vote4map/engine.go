package vote4map

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/Sledro/hllrcon/internal/chatlog"
	"log/slog"
	mathrand "math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	mu              sync.Mutex
	store           *Store
	state           State
	rng             *mathrand.Rand
	client          Executor
	allowWrites     bool
	seedingPath     string
	session         Session
	updated         time.Time
	problem         string
	reason          string
	seen            map[string]time.Time
	cooldown        map[string]time.Time
	logsInitialized bool
	fatal           error
}

func New(store *Store, client Executor, allowWrites bool, seedingPath string) (*Engine, error) {
	s, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &Engine{store: store, state: s, client: client, allowWrites: allowWrites, seedingPath: seedingPath, rng: mathrand.New(mathrand.NewSource(time.Now().UnixNano())), seen: map[string]time.Time{}, cooldown: map[string]time.Time{}}, nil
}
func clone(s State) State {
	data, _ := json.Marshal(s)
	var out State
	_ = json.Unmarshal(data, &out)
	return out
}
func (e *Engine) save(kind string, payload any) error {
	if e.fatal != nil {
		return e.fatal
	}
	if err := e.store.Save(e.state, kind, payload); err != nil {
		e.fatal = fmt.Errorf("Vote4Map persistence failed; restart required: %w", err)
		e.problem = e.fatal.Error()
		return e.fatal
	}
	if kind != "" {
		slog.Info("[VOTE4MAP-HISTORY] " + kind)
	}
	return nil
}
func (e *Engine) message(key string, vars map[string]string) string {
	m := e.state.Config.Messages[e.state.Config.Language]
	values := map[string]string{"start": m.Start, "registered": m.Registered, "changed": m.Changed, "result": m.Result, "insufficient": m.Insufficient, "unconfirmed": m.Unconfirmed, "cancelled": m.Cancelled, "invalid": m.Invalid, "inactive": m.Inactive, "locked": m.Locked, "next": m.Next}
	text := values[key]
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{"+k+"}", v)
	}
	return text
}
func (e *Engine) broadcast(text string) {
	if _, err := execute(e.client, "ServerBroadcast", map[string]string{"Message": text}); err != nil {
		slog.Warn("[VOTE4MAP-RCON] broadcast failed", "error", err)
	}
}
func (e *Engine) name(id string) string {
	if m, ok := e.state.Catalog[id]; ok {
		return m.Name
	}
	if id == "" {
		if e.state.Config.Language == "de" {
			return "nicht bestätigt"
		}
		return "not confirmed"
	}
	return id
}
func (e *Engine) options(b *Ballot, counts bool) string {
	rows := []string{}
	for i, c := range b.Candidates {
		history := fmt.Sprintf("Last played %d rounds ago", c.RoundsAgo)
		if c.Played == 0 {
			history = "Never played"
		}
		if e.state.Config.Language == "de" {
			history = fmt.Sprintf("Zuletzt vor %d Runden gespielt", c.RoundsAgo)
			if c.Played == 0 {
				history = "Noch nie gespielt"
			}
		}
		if counts {
			history = fmt.Sprintf("%d votes", b.Counts[i])
			if e.state.Config.Language == "de" {
				history = fmt.Sprintf("%d Stimmen", b.Counts[i])
			}
		}
		rows = append(rows, fmt.Sprintf("[%d] %s – %s", i+1, c.Name, history))
	}
	return strings.Join(rows, "\n")
}
func (e *Engine) announcement(b *Ballot) string {
	return e.message("start", map[string]string{"options": e.options(b, false), "count": strconv.Itoa(len(b.Candidates)), "minutes": fmt.Sprintf("%.1f", time.Until(b.Ends).Minutes())})
}
func (e *Engine) blocked(now time.Time) string {
	if !e.state.Config.Enabled {
		return "Vote4Map disabled"
	}
	if e.session.MapID == "" || now.Sub(e.updated) > 15*time.Second || e.problem != "" {
		return "Fresh RCON session required"
	}
	if e.session.Players < e.state.Config.MinPlayers {
		return "Minimum player count not reached"
	}
	if !e.state.Config.AllowSeeding {
		if blocked, reason := SeedingBlocked(e.seedingPath, e.session.MapID, now); blocked {
			return reason
		}
	}
	return ""
}
func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func (e *Engine) start(ids []string, now time.Time) error {
	if reason := e.blocked(now); reason != "" {
		return fmt.Errorf("%s", reason)
	}
	if e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
		return fmt.Errorf("a ballot is already active or awaiting confirmation")
	}
	ranking := Rank(e.state, now)
	candidates := Select(ranking, e.state.Config.Options, e.rng)
	if len(ids) > 0 {
		if len(ids) > e.state.Config.Options {
			return fmt.Errorf("too many candidates")
		}
		candidates = nil
		seen := map[string]bool{}
		rank := Rank(e.state, now)
		for _, id := range ids {
			found := false
			for _, r := range rank {
				if r.ID == id && r.Eligible && !seen[id] {
					candidates = append(candidates, r)
					seen[id] = true
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("candidate is unknown, duplicate or excluded: %s", id)
			}
		}
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no eligible maps")
	}
	if e.session.Remaining != nil && *e.session.Remaining <= e.state.Config.DurationSeconds+30 {
		return fmt.Errorf("insufficient remaining match time")
	}
	for _, r := range ranking {
		slog.Info("[VOTE4MAP-ROTATION] evaluated", "map", r.ID, "eligible", r.Eligible, "priority", r.Priority, "reason", r.Reason)
	}
	b := &Ballot{ID: newID(), Round: e.state.Round, Candidates: candidates, Started: now, Ends: now.Add(time.Duration(e.state.Config.DurationSeconds) * time.Second), Reminder: now, Status: "active", Counts: make([]int, len(candidates)), MinVotes: e.state.Config.MinVotes, AllowChanges: e.state.Config.AllowChanges, AdminNotices: map[string]time.Time{"enabled": now}}
	e.state.Ballot = b
	e.state.Votes = map[string]int{}
	e.state.AutoRound = e.state.Round
	for _, c := range candidates {
		h := e.state.History[c.ID]
		h.Nominations++
		h.LastNominated = now
		e.state.History[c.ID] = h
		slog.Info("[VOTE4MAP-ROTATION] nominated", "map", c.ID, "priority", c.Priority, "reason", c.Reason)
	}
	if err := e.save("ballot_started", b); err != nil {
		return err
	}
	e.broadcast(e.announcement(b))
	return e.processAdminNotices(now)
}
func (e *Engine) cancel(reason string) error {
	b := e.state.Ballot
	if b == nil || (b.Status != "active" && b.Status != "pending") {
		return fmt.Errorf("no cancellable ballot")
	}
	b.Status = "cancelled"
	b.LastError = reason
	if err := e.save("ballot_cancelled", b); err != nil {
		return err
	}
	e.broadcast(e.message("cancelled", map[string]string{"reason": reason}))
	return nil
}
func (e *Engine) finish(now time.Time) error {
	b := e.state.Ballot
	if b == nil || b.Status != "active" {
		return fmt.Errorf("no active ballot")
	}
	b.Winner = Tally(b, e.state.Votes, e.rng)
	b.Ends = now
	for i, c := range b.Candidates {
		h := e.state.History[c.ID]
		h.Results++
		if b.Total > 0 {
			h.VoteShareTotal += float64(b.Counts[i]) * 100 / float64(b.Total)
		}
		if c.ID == b.Winner {
			h.Wins++
		} else {
			h.Misses++
		}
		e.state.History[c.ID] = h
	}
	if b.Winner == "" {
		b.Status = "completed"
	} else {
		b.Status = "pending"
	}
	// Persist the winner before touching RCON. A restart retries this same result.
	if err := e.save("ballot_result", b); err != nil {
		return err
	}
	if b.Winner == "" {
		e.broadcast(e.message("insufficient", nil))
		return e.processAdminNotices(now)
	}
	if err := e.apply(now); err != nil {
		return err
	}
	return e.processAdminNotices(now)
}
func (e *Engine) apply(now time.Time) error {
	b := e.state.Ballot
	if b == nil || b.Status != "pending" || now.Before(b.RetryAt) {
		return nil
	}
	if b.Round != e.state.Round {
		return e.cancel("Round ended before winner confirmation")
	}
	b.Attempts++
	b.RetryAt = now.Add(15 * time.Second)
	if err := e.save("sequence_attempt", map[string]any{"ballot": b.ID, "winner": b.Winner, "attempt": b.Attempts}); err != nil {
		return err
	}
	err := SetNext(e.client, e.session, b.Winner, e.allowWrites)
	if err != nil {
		b.LastError = err.Error()
		if b.Attempts >= 3 || !e.allowWrites {
			b.Status = "error"
		}
		if saveErr := e.save("sequence_failed", b); saveErr != nil {
			return saveErr
		}
		slog.Warn("[VOTE4MAP-RCON] next map unconfirmed", "error", err, "attempt", b.Attempts)
		if b.Status == "error" {
			e.broadcast(e.message("unconfirmed", map[string]string{"map": e.name(b.Winner)}))
		}
		return nil
	}
	b.Status = "completed"
	b.LastError = ""
	e.state.Next = b.Winner
	if err = e.save("sequence_confirmed", b); err != nil {
		return err
	}
	winnerVotes := 0
	for i, c := range b.Candidates {
		if c.ID == b.Winner {
			winnerVotes = b.Counts[i]
			break
		}
	}
	e.broadcast(e.message("result", map[string]string{"map": e.name(b.Winner), "votes": strconv.Itoa(winnerVotes)}))
	return nil
}

// Poll is serialized with administrative actions and chat votes. A failed read
// never finalizes a ballot against stale match data.
func (e *Engine) Poll(now time.Time) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.fatal != nil {
		return e.fatal
	}
	live, err := ReadSession(e.client)
	if err != nil {
		e.problem = err.Error()
		return err
	}
	e.session = live
	e.updated = now
	e.problem = ""
	oldMap := e.state.Current
	timerReset := oldMap == live.MapID && live.Remaining != nil && e.state.LastRemaining != nil && *live.Remaining > *e.state.LastRemaining+120
	changed := oldMap != "" && oldMap != live.MapID
	gap := now.Sub(e.state.LastObserved)
	if oldMap != "" && !changed && !timerReset && gap > 30*time.Second && e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
		continuous := false
		if e.state.LastRemaining != nil && live.Remaining != nil {
			expected := float64(*e.state.LastRemaining) - gap.Seconds()
			delta := float64(*live.Remaining) - expected
			continuous = expected > 0 && delta >= -30 && delta <= 30
		}
		if !continuous {
			if err = e.cancel("Match continuity unknown after observation gap"); err != nil {
				return err
			}
		}
	}
	if oldMap == "" || changed || timerReset {
		if e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
			if err = e.cancel("Map changed or match timer reset"); err != nil {
				return err
			}
		}
		if changed {
			e.state.RoundNumber++
			e.state.Recent = append([]string{oldMap}, e.state.Recent...)
			if len(e.state.Recent) > 101 {
				e.state.Recent = e.state.Recent[:101]
			}
		}
		// A timer reset alone can also be an administrative extension. Do not invent
		// completed rounds or reset map priority from that ambiguous evidence.
		if !timerReset {
			e.state.Round = newID()
		}
		e.state.Current = live.MapID
		e.state.Next = ""
		if !timerReset {
			h := e.state.History[live.MapID]
			h.Played++
			h.LastPlayed = now
			h.LastRound = e.state.RoundNumber
			h.Misses = 0
			e.state.History[live.MapID] = h
		}
		if err = e.save("map_observed", map[string]any{"map": live.MapID, "previous": oldMap, "timerReset": timerReset, "round": e.state.Round}); err != nil {
			return err
		}
	}
	if _, ok := e.state.Catalog[live.MapID]; !ok {
		name := live.MapName
		if name == "" {
			name = live.MapID
		}
		e.state.Catalog[live.MapID] = Map{live.MapID, name, live.GameMode}
	}
	e.state.LastRemaining = live.Remaining
	e.state.LastObserved = now
	// This is read-only and also imports server-supplied map IDs/names.
	if seq, index, seqErr := ReadSequence(e.client, live.MapID); seqErr == nil {
		e.state.Next = seq.Maps[(index+1)%len(seq.Maps)].ID
		for _, m := range seq.Maps {
			name := m.Name
			if name == "" {
				name = m.ID
			}
			e.state.Catalog[m.ID] = Map{m.ID, name, m.Mode}
		}
	} else {
		e.state.Next = ""
	}
	e.reason = e.blocked(now)
	if e.reason != "" && e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
		if err = e.cancel(e.reason); err != nil {
			return err
		}
	}
	body, logErr := execute(e.client, "GetAdminLog", map[string]string{"LogBackTrackTime": "60", "Filters": ""})
	if logErr != nil {
		e.problem = "Chat log unavailable: " + logErr.Error()
		return logErr
	}
	raw, ok := body.(string)
	if !ok {
		data, _ := json.Marshal(body)
		raw = string(data)
	}
	if e.state.Config.Enabled {
		if err = e.processLogs(raw, now); err != nil {
			return err
		}
	} else {
		e.logsInitialized = false
	}
	b := e.state.Ballot
	if b != nil && b.Status == "active" {
		if e.reason != "" {
			if err = e.cancel(e.reason); err != nil {
				return err
			}
		} else if !now.Before(b.Ends) {
			if err = e.finish(now); err != nil {
				return err
			}
		} else if e.state.Config.ReminderSeconds > 0 && now.Sub(b.Reminder) >= time.Duration(e.state.Config.ReminderSeconds)*time.Second {
			b.Reminder = now
			if err = e.save("ballot_reminder", map[string]string{"ballot": b.ID}); err != nil {
				return err
			}
			e.broadcast(e.announcement(b))
		}
	} else if b != nil && b.Status == "pending" {
		if e.reason != "" {
			if err = e.cancel(e.reason); err != nil {
				return err
			}
		} else if err = e.apply(now); err != nil {
			return err
		}
	} else if e.state.AutoRound != e.state.Round && e.reason == "" && live.Remaining != nil && *live.Remaining <= e.state.Config.StartBeforeSeconds && *live.Remaining > e.state.Config.DurationSeconds+30 {
		if err = e.start(nil, now); err != nil {
			e.reason = err.Error()
		}
	}
	if live.Remaining == nil && e.reason == "" {
		e.reason = "remainingMatchTime unavailable; automatic voting waits for verified match data (manual start available)"
	}
	if err = e.processAdminNotices(now); err != nil {
		return err
	}
	return e.save("", nil)
}
func (e *Engine) processLogs(raw string, now time.Time) error {
	for key, at := range e.seen {
		if now.Sub(at) > 2*time.Minute {
			delete(e.seen, key)
		}
	}
	for key, at := range e.cooldown {
		if now.Sub(at) > 2*time.Minute {
			delete(e.cooldown, key)
		}
	}
	events := []chatlog.Event{}
	for _, line := range chatlog.Lines(raw) {
		if event, ok := chatlog.Parse(line); ok {
			events = append(events, event)
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].Timestamp < events[j].Timestamp })
	for _, event := range events {
		key := event.Key()
		if _, ok := e.seen[key]; ok {
			continue
		}
		e.seen[key] = now
		if !e.logsInitialized {
			continue
		}
		stamp, err := strconv.ParseInt(event.Timestamp, 10, 64)
		if err != nil || stamp > now.Unix()+5 || stamp < now.Unix()-65 {
			continue
		}
		b := e.state.Ballot
		if b != nil && stamp < b.Started.Unix() {
			continue
		}
		eventAt := time.Unix(stamp, 0)
		if eventAt.Sub(e.cooldown[event.PlayerID]) < 2*time.Second {
			continue
		}
		reply, handled, err := e.chat(event.PlayerID, event.Message, eventAt)
		if err != nil {
			return err
		}
		if !handled {
			continue
		}
		e.cooldown[event.PlayerID] = eventAt
		if _, err = execute(e.client, "MessagePlayer", map[string]string{"PlayerId": event.PlayerID, "Message": reply}); err != nil {
			slog.Warn("[VOTE4MAP-RCON] private confirmation failed", "error", err)
		}
	}
	e.logsInitialized = true
	return nil
}
func (e *Engine) chat(player, message string, now time.Time) (string, bool, error) {
	fields := strings.Fields(strings.ToLower(message))
	if len(fields) == 0 || player == "" {
		return "", false, nil
	}
	command := fields[0]
	if command != "!vote" && command != "!votes" && command != "!maps" && command != "!nextmap" {
		return "", false, nil
	}
	b := e.state.Ballot
	if command == "!nextmap" {
		return e.message("next", map[string]string{"map": e.name(e.state.Next)}), true, nil
	}
	if b == nil || b.Status != "active" || !now.Before(b.Ends) {
		return e.message("inactive", nil), true, nil
	}
	if command == "!maps" {
		return e.options(b, false), true, nil
	}
	if command == "!votes" {
		return e.options(b, true), true, nil
	}
	invalid := e.message("invalid", map[string]string{"count": strconv.Itoa(len(b.Candidates))})
	if len(fields) != 2 {
		return invalid, true, nil
	}
	n, err := strconv.Atoi(fields[1])
	if err != nil || n < 1 || n > len(b.Candidates) {
		return invalid, true, nil
	}
	index := n - 1
	old, voted := e.state.Votes[player]
	if voted && old != index && !b.AllowChanges {
		return e.message("locked", nil), true, nil
	}
	key := "registered"
	if voted && old != index {
		key = "changed"
	}
	if !voted || old != index {
		e.state.Votes[player] = index
		b.Counts = make([]int, len(b.Candidates))
		for _, i := range e.state.Votes {
			b.Counts[i]++
		}
		b.Total = len(e.state.Votes)
		// Audit the aggregate, never platform IDs or chat text.
		if err = e.save("vote_registered", map[string]any{"ballot": b.ID, "counts": b.Counts, "total": b.Total}); err != nil {
			return "", true, err
		}
	}
	return e.message(key, map[string]string{"map": b.Candidates[index].Name}), true, nil
}

type Snapshot struct {
	Status                string      `json:"status"`
	Error                 string      `json:"error"`
	Reason                string      `json:"reason"`
	UpdatedAt             time.Time   `json:"updatedAt"`
	ServerTime            time.Time   `json:"serverTime"`
	Current               string      `json:"current"`
	Next                  string      `json:"next"`
	Players               int         `json:"players"`
	StartIn               *int        `json:"startIn"`
	Participation         float64     `json:"participation"`
	Leader                string      `json:"leader"`
	Ballot                *Ballot     `json:"ballot"`
	Config                Config      `json:"config"`
	Rotation              []Candidate `json:"rotation"`
	Preview               []Candidate `json:"preview"`
	SequenceWritesAllowed bool        `json:"sequenceWritesAllowed"`
	Events                []Event     `json:"events"`
}

func (e *Engine) Snapshot(now time.Time) (Snapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := clone(e.state)
	status := "waiting"
	if !s.Config.Enabled {
		status = "disabled"
	} else if s.Ballot != nil && (s.Ballot.Status == "active" || s.Ballot.Status == "pending") {
		status = "active"
	}
	if e.problem != "" || now.Sub(e.updated) > 15*time.Second {
		status = "error"
	}
	rows := Rank(s, now)
	rng := mathrand.New(mathrand.NewSource(int64(s.RoundNumber) + 1))
	preview := Select(rows, s.Config.Options, rng)
	events, err := e.store.Events()
	if err != nil {
		return Snapshot{}, err
	}
	var start *int
	if e.session.Remaining != nil {
		v := *e.session.Remaining - s.Config.StartBeforeSeconds
		if v < 0 {
			v = 0
		}
		start = &v
	}
	participation := 0.0
	leader := ""
	max := 0
	leaders := 0
	if s.Ballot != nil && (s.Ballot.Status == "active" || s.Ballot.Status == "pending") {
		if e.session.Players > 0 {
			participation = float64(s.Ballot.Total) * 100 / float64(e.session.Players)
			if participation > 100 {
				participation = 100
			}
		}
		for i, c := range s.Ballot.Counts {
			if c > max {
				max = c
				leader = s.Ballot.Candidates[i].ID
				leaders = 1
			} else if c == max && c > 0 {
				leaders++
			}
		}
	}
	if leaders > 1 {
		leader = ""
	}
	return Snapshot{status, e.problem, e.reason, e.updated, now, s.Current, s.Next, e.session.Players, start, participation, leader, s.Ballot, s.Config, rows, preview, e.allowWrites, events}, nil
}

type Action struct {
	Action         string   `json:"action"`
	Candidates     []string `json:"candidates"`
	Confirm        string   `json:"confirm"`
	Config         *Config  `json:"config"`
	SimulatedVotes []int    `json:"simulatedVotes"`
}

func (e *Engine) Action(a Action, now time.Time) (any, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.fatal != nil {
		return nil, e.fatal
	}
	switch a.Action {
	case "config":
		if a.Config == nil {
			return nil, fmt.Errorf("missing config")
		}
		if err := a.Config.Validate(e.state.Catalog); err != nil {
			return nil, err
		}
		e.state.Config = *a.Config
		if !a.Config.Enabled && e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
			if err := e.cancel("Module disabled by administrator"); err != nil {
				return nil, err
			}
		}
		slog.Info("[VOTE4MAP-CONFIG] settings updated")
		return nil, e.save("admin_config", a.Config)
	case "start":
		return nil, e.start(a.Candidates, now)
	case "cancel":
		return nil, e.cancel("Administrator request")
	case "finish":
		if e.blocked(now) != "" {
			return nil, fmt.Errorf("fresh eligible match required")
		}
		return nil, e.finish(now)
	case "reset":
		if a.Confirm != "RESET VOTE4MAP HISTORY" {
			return nil, fmt.Errorf("explicit reset confirmation required")
		}
		if e.state.Ballot != nil && (e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending") {
			return nil, fmt.Errorf("cancel ballot before resetting history")
		}
		e.state.History = map[string]History{}
		e.state.Recent = nil
		e.state.RoundNumber = 0
		return nil, e.save("admin_history_reset", map[string]string{"confirmation": a.Confirm})
	case "simulate":
		candidates := Select(Rank(e.state, now), e.state.Config.Options, mathrand.New(mathrand.NewSource(42)))
		b := Ballot{Candidates: candidates, Counts: make([]int, len(candidates)), MinVotes: e.state.Config.MinVotes, Status: "simulation"}
		// A dry-run computes a ballot/result without votes, persistence, broadcasts,
		// auto-round markers, nomination counters or game-server commands.
		if len(a.SimulatedVotes) > 100 {
			return nil, fmt.Errorf("at most 100 simulated votes")
		}
		votes := map[string]int{}
		for i, n := range a.SimulatedVotes {
			if n < 1 || n > len(candidates) {
				return nil, fmt.Errorf("invalid simulated option %d", n)
			}
			votes[strconv.Itoa(i)] = n - 1
		}
		b.Winner = Tally(&b, votes, mathrand.New(mathrand.NewSource(42)))
		return b, nil
	default:
		return nil, fmt.Errorf("unknown administrative action")
	}
}
func (e *Engine) Run(ctx context.Context, reconnect func() error) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	lastProblem := ""
	lastLog := time.Time{}
	for {
		if ctx.Err() != nil {
			return
		}
		if err := e.Poll(time.Now().UTC()); err != nil {
			if err.Error() != lastProblem || time.Since(lastLog) >= time.Minute {
				slog.Warn("[VOTE4MAP] poll failed", "error", err)
				lastProblem = err.Error()
				lastLog = time.Now()
			}
			e.mu.Lock()
			fatal := e.fatal != nil
			e.mu.Unlock()
			if fatal {
				return
			}
			if reconnect != nil {
				_ = reconnect()
			}
		} else {
			lastProblem = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
