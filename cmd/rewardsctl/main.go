// rewardsctl performs local validation/migration; it makes no RCON connection.
package main

import (
	"encoding/json"
	"fmt"
	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/rewards"
	"os"
	"path/filepath"
)

func run() error {
	path := os.Getenv("VIP_REWARD_DB")
	store, err := rewards.Open(path, monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")))
	if err != nil {
		return err
	}
	defer store.Close()
	directory := os.Getenv("VIP_REWARD_DIR")
	if directory == "" {
		directory = filepath.Dir(path)
	}
	if err := store.ImportLegacy(directory); err != nil {
		return err
	}
	if protectionPath := os.Getenv("VIP_PROTECTION_PATH"); protectionPath != "" {
		if _, err := rewards.LoadProtection(protectionPath); err != nil {
			return err
		}
	}
	summary, err := store.Summary()
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"valid": true, "counts": summary.Counts})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
