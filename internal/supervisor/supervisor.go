// Package supervisor runs the existing modules as isolated child processes.
package supervisor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
)

type Module struct {
	Name, Executable string
	Env              []string
}

func Run(ctx context.Context, modules []Module, directory string) {
	var group sync.WaitGroup
	for _, module := range modules {
		group.Add(1)
		go func(module Module) { defer group.Done(); runModule(ctx, module, directory) }(module)
	}
	group.Wait()
}

func runModule(ctx context.Context, module Module, directory string) {
	reporter := monitoring.NewReporter(module.Name)
	for ctx.Err() == nil {
		reporter.Set("starting", "", nil)
		moduleEnvironment, err := ReadModuleEnvironment(os.Getenv("REISFELD_MODULE_CONFIG_DIR"), module.Name)
		if err != nil {
			reporter.Set("error", "Modulkonfiguration", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
				continue
			}
		}
		command := exec.Command(module.Executable)
		command.Stdout, command.Stderr = os.Stdout, os.Stderr
		command.Env = append(os.Environ(), module.Env...)
		command.Env = append(command.Env, moduleEnvironment...)
		command.Env = append(command.Env, "REISFELD_MODULE="+module.Name)
		if err := command.Start(); err != nil {
			reporter.Set("error", "start", err)
			log.Printf("[SUITE] %s start failed: %v", module.Name, err)
		} else {
			done := make(chan error, 1)
			go func() { done <- command.Wait() }()
			ticker := time.NewTicker(10 * time.Second)
			started := time.Now()
			running := true
			for running {
				select {
				case err := <-done:
					if err == nil {
						err = fmt.Errorf("module exited")
					}
					reporter.Set("restarting", "", err)
					log.Printf("[SUITE] %s exited: %v", module.Name, err)
					running = false
				case <-ctx.Done():
					stop(command, done)
					running = false
				case <-ticker.C:
					status := monitoring.Read(directory, module.Name, time.Now())
					if module.Name != "web" && time.Since(started) > 2*time.Minute && (status.UpdatedAt.IsZero() || time.Since(status.UpdatedAt) > 2*time.Minute) {
						log.Printf("[SUITE] %s has no RCON activity; restarting", module.Name)
						stop(command, done)
						// An uncertain VIP command is persisted before dispatch and will
						// become a review item, never an unchecked duplicate grant.
						reporter.Set("restarting", "watchdog", fmt.Errorf("no RCON activity for two minutes"))
						running = false
					}
				}
			}
			ticker.Stop()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func stop(command *exec.Cmd, done <-chan error) {
	_ = command.Process.Signal(syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(12 * time.Second):
		_ = command.Process.Kill()
		<-done
	}
}

// Private per-module files preserve existing settings during migration.
func ReadModuleEnvironment(directory, name string) ([]string, error) {
	if directory == "" {
		return nil, nil
	}
	if !monitoring.ValidName(name) {
		return nil, fmt.Errorf("invalid module name")
	}
	data, err := os.ReadFile(filepath.Join(directory, name+".json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var values map[string]string
	if err = json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("invalid environment for %s", name)
	}
	result := []string{}
	for key, value := range values {
		if key == "" || strings.ContainsAny(key, "=\x00") || strings.ContainsRune(value, '\x00') {
			return nil, fmt.Errorf("invalid environment entry")
		}
		result = append(result, key+"="+value)
	}
	return result, nil
}

func DefaultModules(binaryDirectory string) []Module {
	modules := []Module{{Name: "web", Executable: filepath.Join(binaryDirectory, "hllrcon")}}
	if os.Getenv("VIP_REWARD_ENGINE") == "sqlite" {
		modules = append(modules, Module{Name: "rewards", Executable: filepath.Join(binaryDirectory, "vip-worker")})
	}
	for _, module := range []struct{ Name, Binary, Flag string }{
		{"seeding", "seeding-monitor", "SEEDING_MODULE_ENABLED"},
		{"welcome", "welcome-monitor", "WELCOME_MODULE_ENABLED"},
		{"squadlead", "squad-monitor", "SQUAD_MODULE_ENABLED"},
		{"chat", "chat-monitor", "CHAT_MODULE_ENABLED"},
	} {
		if os.Getenv(module.Flag) == "false" {
			monitoring.NewReporter(module.Name).Set("disabled", "", nil)
			continue
		}
		modules = append(modules, Module{Name: module.Name, Executable: filepath.Join(binaryDirectory, module.Binary)})
	}
	return modules
}
