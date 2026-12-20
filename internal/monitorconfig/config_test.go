package monitorconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func environment(t *testing.T) {
	t.Helper()
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	t.Setenv("RCON_HOST", "test")
	t.Setenv("RCON_PORT", "1")
	t.Setenv("REISFELD_MODULE_CONFIG_DIR", "")
}

func TestImportedModulePathsMatchVPSAndNormalizeOldCountdown(t *testing.T) {
	environment(t)
	runtime := t.TempDir()
	t.Setenv("REISFELD_MODULE_CONFIG_DIR", runtime)
	t.Setenv("SEEDING_CONFIG_PATH", filepath.Join(t.TempDir(), "missing-config.json"))
	imported := filepath.Join(t.TempDir(), "imported-seeding")
	legacy := Defaults("seeding")
	legacy.Enabled = true
	legacy.Mode = "live"
	legacy.SendWarnings = true
	legacy.PunishEnabled = true
	legacy.WarningMessageDE = "SEEDING! Kehre innerhalb von 10 Sekunden in deinen Bereich zurueck, sonst wirst du bestraft!"
	legacy.WarningMessageEN = "SEEDING! Return to your side within 10 seconds or you will be punished!"
	write := func(path string, value any) {
		t.Helper()
		data, _ := json.Marshal(value)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(imported, legacy)
	write(filepath.Join(runtime, "seeding.json"), map[string]string{"SEEDING_CONFIG_PATH": imported})
	write(Path("seeding"), map[string]any{"enabled": false, "playerLimit": 40, "graceSeconds": 25, "zoneTolerance": 75, "punishEnabled": true})
	cfg, err := Load("seeding")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled || cfg.ZoneTolerance != 75 || !cfg.SendWarnings || cfg.GraceSeconds != 25 {
		t.Fatalf("VPS panel/legacy merge wrong: %+v", cfg)
	}
	if message := Render(cfg.WarningMessageDE, cfg); !strings.Contains(message, "25 Sekunden") || strings.Contains(message, "10 Sekunden") || strings.Contains(message, "wirst du bestraft") {
		t.Fatal(message)
	}
	fallback := filepath.Join(t.TempDir(), "wrong-chat.json")
	t.Setenv("CHAT_CONFIG_PATH", fallback)
	importedChat := filepath.Join(t.TempDir(), "imported-chat.json")
	write(filepath.Join(runtime, "chat.json"), map[string]string{"CHAT_CONFIG_PATH": importedChat})
	path, err := ChatPath()
	if err != nil || path != importedChat {
		t.Fatal(path, err)
	}
	if err = os.WriteFile(filepath.Join(runtime, "chat.json"), []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = ChatPath(); err == nil {
		t.Fatal("malformed module config silently fell back to wrong path")
	}
}
func TestLegacySeedingAndPanelUseSameEffectiveValues(t *testing.T) {
	environment(t)
	path := filepath.Join(t.TempDir(), "seeding.json")
	t.Setenv("SEEDING_CONFIG_PATH", path)
	legacy := Defaults("seeding")
	legacy.Mode = "live"
	legacy.PunishEnabled = true
	legacy.SendWarnings = true
	data, _ := json.Marshal(legacy)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path("seeding"), []byte(`{"enabled":true,"playerLimit":55,"graceSeconds":25,"zoneTolerance":500,"punishEnabled":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load("seeding")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PlayerLimit != 55 || cfg.Mode != "warn_only" || cfg.PunishEnabled || !cfg.SendWarnings {
		t.Fatalf("overlay=%+v", cfg)
	}
	if !strings.Contains(SeedingRules(cfg), "55") || Render("Return in {graceSeconds}s", cfg) != "Return in 25s" {
		t.Fatal("stale message")
	}
}
func TestEveryPanelConfigIsValidatedAndReloaded(t *testing.T) {
	environment(t)
	for _, name := range []string{"seeding", "welcome", "squadlead", "mic"} {
		cfg, err := Load(name)
		if err != nil {
			t.Fatal(name, err)
		}
		cfg.Enabled = !cfg.Enabled
		data, _ := json.Marshal(cfg)
		if err = os.WriteFile(Path(name), data, 0600); err != nil {
			t.Fatal(err)
		}
		got, err := Load(name)
		if err != nil || got != cfg {
			t.Fatalf("%s got=%+v err=%v", name, got, err)
		}
		if err = os.WriteFile(Path(name), []byte(`{broken`), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = Load(name); err == nil {
			t.Fatal("invalid config accepted", name)
		}
	}
}

func TestCompletePanelConfigDoesNotDependOnOldSeedingPath(t *testing.T) {
	environment(t)
	t.Setenv("SEEDING_CONFIG_PATH", filepath.Join(t.TempDir(), "missing.json"))
	cfg := Defaults("seeding")
	cfg.PlayerLimit = 55
	data, _ := json.Marshal(cfg)
	if err := os.WriteFile(Path("seeding"), data, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Load("seeding")
	if err != nil || got != cfg {
		t.Fatal(got, err)
	}
	for _, invalid := range []string{"null", `{"enabled":null}`} {
		if err := os.WriteFile(Path("welcome"), []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load("welcome"); err == nil {
			t.Fatal("null config accepted")
		}
	}
}
func TestAppliedRequiresMatchingFreshProcessAcknowledgement(t *testing.T) {
	environment(t)
	cfg := Defaults("seeding")
	if applied, _ := Applied("seeding", cfg, time.Now()); applied {
		t.Fatal("save is not apply")
	}
	Acknowledge("seeding", cfg, nil, "Dry run")
	if applied, s := Applied("seeding", cfg, time.Now()); !applied || s.Restrictions != "Dry run" {
		t.Fatal(s)
	}
	newer := cfg
	newer.PlayerLimit = 55
	if applied, _ := Applied("seeding", newer, time.Now()); applied {
		t.Fatal("old version accepted")
	}
	if applied, _ := Applied("seeding", cfg, time.Now().Add(time.Minute)); applied {
		t.Fatal("stale process accepted")
	}
	t.Setenv("RCON_HOST", "other")
	if applied, _ := Applied("seeding", cfg, time.Now()); applied {
		t.Fatal("wrong server accepted")
	}
}
