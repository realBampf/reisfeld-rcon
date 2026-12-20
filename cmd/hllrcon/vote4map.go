package main

import (
	"context"
	"github.com/Sledro/hllrcon/api"
	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/vote4map"
	"github.com/Sledro/hllrcon/rcon"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Run in the existing web module/container with a dedicated RCON connection.
// UI sessions cannot change the background worker's target server.
func startVote4Map(handler *api.API) func() {
	noop := func() {}
	host, password := os.Getenv("RCON_HOST"), os.Getenv("RCON_PASSWORD")
	port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
	if host == "" || password == "" || err != nil || port < 1 || port > 65535 {
		slog.Warn("[VOTE4MAP] managed RCON environment unavailable")
		return noop
	}
	path := os.Getenv("VOTE4MAP_DB")
	if path == "" {
		dir := os.Getenv("REISFELD_DATA_DIR")
		if dir == "" {
			dir = "/data"
		}
		path = filepath.Join(dir, "vote4map", "vote4map.sqlite")
	}
	store, err := vote4map.Open(path, monitoring.ServerID(host, strconv.Itoa(port)))
	if err != nil {
		slog.Error("[VOTE4MAP-HISTORY] database unavailable", "error", err)
		return noop
	}
	client := rcon.NewClient(host, port, password, 5*time.Second, 1048576, 10485760)
	seedPath := os.Getenv("SEEDING_STATUS_PATH")
	if seedPath == "" {
		seedPath = "/status/status.json"
	}
	engine, err := vote4map.New(store, client, os.Getenv("VOTE4MAP_ALLOW_SEQUENCE_WRITES") == "true", seedPath)
	if err != nil {
		store.Close()
		slog.Error("[VOTE4MAP-HISTORY] state cannot be loaded", "error", err)
		return noop
	}
	handler.SetVote4Map(engine)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); engine.Run(ctx, client.Connect) }()
	slog.Info("[VOTE4MAP] worker started", "sequenceWrites", os.Getenv("VOTE4MAP_ALLOW_SEQUENCE_WRITES") == "true")
	return func() { cancel(); <-done; client.Close(); store.Close() }
}
