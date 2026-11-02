package monitoring

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStatusFreshnessAndUnknownFiles(t *testing.T) {
	directory := t.TempDir()
	if err := Write(directory, Status{Name: "chat", State: "ok", LastSuccess: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if status := Read(directory, "chat", time.Now()); status.State != "ok" {
		t.Fatalf("status=%v", status)
	}
	if status := Read(directory, "chat", time.Now().Add(time.Minute)); status.State != "stale" {
		t.Fatalf("status=%v", status)
	}
	Write(directory, Status{Name: "rewards", State: "disabled"})
	if status := Read(directory, "rewards", time.Now().Add(time.Hour)); status.State != "disabled" {
		t.Fatal("disabled falsely became stale")
	}
	os.WriteFile(filepath.Join(directory, "chat.json"), []byte("invalid"), 0600)
	if status := Read(directory, "chat", time.Now()); status.State != "unknown" {
		t.Fatal("corrupt status reported healthy")
	}
	if err := Write(directory, Status{Name: "../escape"}); err == nil {
		t.Fatal("invalid name accepted")
	}
}
