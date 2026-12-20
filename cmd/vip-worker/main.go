package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/rewards"
	"github.com/Sledro/hllrcon/rcon"
)

func run(ctx context.Context, reporter *monitoring.Reporter) error {
	path := os.Getenv("VIP_REWARD_DB")
	if path == "" {
		return errors.New("VIP_REWARD_DB fehlt")
	}
	store, err := rewards.Open(path, monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")))
	if err != nil {
		return err
	}
	defer store.Close()
	lockContext, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	unlock, err := rewards.Lock(lockContext, path+".worker.lock")
	if err != nil {
		return fmt.Errorf("anderer VIP-Worker aktiv: %w", err)
	}
	defer unlock()
	legacyDir := os.Getenv("VIP_REWARD_DIR")
	if legacyDir == "" {
		legacyDir = filepath.Dir(path)
	}
	if err := store.ImportLegacy(legacyDir); err != nil {
		return err
	}
	if err := store.RecoverUncertain(); err != nil {
		return err
	}
	enabled := os.Getenv("VIP_REWARD_ENABLE") == "true"
	var client *rcon.Client
	connected := false
	if enabled {
		port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
		if err != nil || port < 1 || port > 65535 {
			return errors.New("RCON_PORT ungueltig")
		}
		if os.Getenv("RCON_HOST") == "" || os.Getenv("RCON_PASSWORD") == "" {
			return errors.New("RCON-Zugang fehlt")
		}
		client = rcon.NewClient(os.Getenv("RCON_HOST"), port, os.Getenv("RCON_PASSWORD"), 10*time.Second, 1<<20, 10<<20)
		defer client.Close()
	}
	worker := rewards.Worker{Store: store, Client: client, Enabled: enabled, Expire: os.Getenv("VIP_REWARD_EXPIRE") == "true", ProtectionPath: os.Getenv("VIP_PROTECTION_PATH"), MutationLockPath: path + ".mutation.lock"}
	reporter.SetFeatures(map[string]bool{"rewardEnabled": worker.Enabled, "expiryEnabled": worker.Expire})
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		if !enabled {
			reporter.Set("disabled", "Vergabe deaktiviert; Ansprueche werden gespeichert", nil)
		} else {
			if !connected {
				if err := client.Connect(); err != nil {
					reporter.Set("reconnecting", "Login", err)
				} else {
					connected = true
				}
			}
			if connected {
				if err := worker.Tick(ctx); err != nil {
					reporter.Set("degraded", "VIP-Auftrag", err)
					log.Printf("[REWARDS] %v", err)
					client.Close()
					connected = false
				} else {
					reporter.Set("ok", "Auftragswarteschlange geprueft", nil)
				}
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	reporter := monitoring.NewReporter("rewards")
	for ctx.Err() == nil {
		if err := run(ctx, reporter); err != nil {
			reporter.Set("error", "Initialisierung", err)
			log.Printf("[REWARDS] %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
}
