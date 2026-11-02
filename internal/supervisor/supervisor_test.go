package supervisor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPrivateModuleConfigurationAndInvalidInput(t *testing.T) {
	directory := t.TempDir()
	os.WriteFile(filepath.Join(directory, "chat.json"), []byte(`{"CHAT_DRY_RUN":"false","RCON_PASSWORD":"private-test-value"}`), 0600)
	values, err := ReadModuleEnvironment(directory, "chat")
	if err != nil || len(values) != 2 {
		t.Fatalf("entries=%d err=%v", len(values), err)
	}
	os.WriteFile(filepath.Join(directory, "chat.json"), []byte(`{"BAD=KEY":"value"}`), 0600)
	if _, err := ReadModuleEnvironment(directory, "chat"); err == nil {
		t.Fatal("invalid environment accepted")
	}
	if _, err := ReadModuleEnvironment(directory, "../outside"); err == nil {
		t.Fatal("invalid name accepted")
	}
}

func TestCancellationStopsRunningChild(t *testing.T) {
	script := filepath.Join(t.TempDir(), "module.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec sleep 60\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MONITOR_STATUS_DIR", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Run(ctx, []Module{{Name: "chat", Executable: script}}, os.Getenv("MONITOR_STATUS_DIR"))
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("child did not stop on cancellation")
	}
}
