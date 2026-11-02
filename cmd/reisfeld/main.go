package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/supervisor"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--health" {
		health()
		return
	}
	if err := initializeData(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	directory := os.Getenv("REISFELD_BINARY_DIR")
	if directory == "" {
		directory = "/app/bin"
	}
	log.Println("[SUITE] ReisfeldRCON starts; modules are supervised independently")
	supervisor.Run(ctx, supervisor.DefaultModules(directory), os.Getenv("MONITOR_STATUS_DIR"))
	log.Println("[SUITE] All modules stopped")
}

func initializeData() error {
	directory := os.Getenv("REISFELD_DATA_DIR")
	if directory == "" {
		return nil
	}
	for _, name := range []string{"status/modules", "runtime", "rewards", "chat", "monitors"} {
		if err := os.MkdirAll(filepath.Join(directory, name), 0750); err != nil {
			return err
		}
	}
	defaults := os.Getenv("REISFELD_DEFAULTS_DIR")
	if defaults == "" {
		return nil
	}
	return filepath.WalkDir(defaults, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(defaults, path)
		if err != nil {
			return err
		}
		target := filepath.Join(directory, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0750)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
		if os.IsExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		_, writeErr := file.Write(data)
		closeErr := file.Close()
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	})
}

func health() {
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("http://127.0.0.1:8080/health")
	if err != nil {
		os.Exit(1)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		os.Exit(1)
	}
	for _, module := range supervisor.DefaultModules("/app/bin") {
		status := monitoring.Read(os.Getenv("MONITOR_STATUS_DIR"), module.Name, time.Now())
		if status.State != "ok" && status.State != "disabled" {
			os.Exit(1)
		}
	}
}
