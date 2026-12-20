// Package monitoring records real RCON activity, not merely process liveness.
package monitoring

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const StaleAfter = 45 * time.Second

var Names = []string{"web", "seeding", "welcome", "squadlead", "chat", "rewards"}

type Status struct {
	Name        string          `json:"name"`
	State       string          `json:"state"`
	UpdatedAt   time.Time       `json:"updatedAt"`
	LastSuccess time.Time       `json:"lastSuccess"`
	Command     string          `json:"command,omitempty"`
	Error       string          `json:"error,omitempty"`
	Server      string          `json:"server,omitempty"`
	PID         int             `json:"pid,omitempty"`
	Features    map[string]bool `json:"features,omitempty"`
}

func ServerID(host, port string) string {
	sum := sha256.Sum256([]byte(host + ":" + port))
	return hex.EncodeToString(sum[:])[:16]
}

func ValidName(name string) bool {
	for _, candidate := range Names {
		if candidate == name {
			return true
		}
	}
	return false
}

func Write(directory string, status Status) error {
	if directory == "" {
		return nil
	}
	if !ValidName(status.Name) {
		return fmt.Errorf("unknown monitor")
	}
	status.UpdatedAt = time.Now().UTC()
	if err := os.MkdirAll(directory, 0750); err != nil {
		return err
	}
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".health-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(0640); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(directory, status.Name+".json"))
}

func Read(directory, name string, now time.Time) Status {
	status := Status{Name: name, State: "unknown"}
	if directory == "" || !ValidName(name) {
		return status
	}
	data, err := os.ReadFile(filepath.Join(directory, name+".json"))
	if err != nil || json.Unmarshal(data, &status) != nil || status.Name != name {
		return Status{Name: name, State: "unknown"}
	}
	if status.State != "disabled" && (now.Sub(status.UpdatedAt) > StaleAfter || status.UpdatedAt.After(now.Add(5*time.Second))) {
		status.State = "stale"
	}
	return status
}

type Reporter struct {
	mu     sync.Mutex
	dir    string
	status Status
}

func NewReporter(name string) *Reporter {
	return &Reporter{dir: os.Getenv("MONITOR_STATUS_DIR"), status: Status{Name: name, PID: os.Getpid(), Server: ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT"))}}
}

func (r *Reporter) SetFeatures(features map[string]bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.Features = make(map[string]bool, len(features))
	for key, value := range features {
		r.status.Features[key] = value
	}
}

func (r *Reporter) Set(state, command string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.State = state
	r.status.Command = command
	r.status.Error = ""
	if err != nil {
		r.status.Error = err.Error()
	}
	if state == "ok" {
		r.status.LastSuccess = time.Now().UTC()
	}
	if err := Write(r.dir, r.status); err != nil {
		// Status failures must be observable and must not masquerade as health.
		fmt.Fprintf(os.Stderr, "[STATUS] %s: %v\n", r.status.Name, err)
	}
}

// Observer is passed to rcon.Client without coupling this package to RCON.
func (r *Reporter) Observer(command string, err error) {
	if err != nil {
		r.Set("reconnecting", command, err)
	} else {
		r.Set("ok", command, nil)
	}
}
