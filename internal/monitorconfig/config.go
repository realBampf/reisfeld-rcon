// Package monitorconfig is the shared source of webpanel and runtime settings.
package monitorconfig

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/Sledro/hllrcon/internal/monitoring"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Enabled          bool    `json:"enabled"`
	PlayerLimit      int     `json:"playerLimit"`
	GraceSeconds     int     `json:"graceSeconds"`
	ZoneTolerance    float64 `json:"zoneTolerance"`
	Mode             string  `json:"mode"`
	SendWarnings     bool    `json:"sendWarnings"`
	WarningMessageDE string  `json:"warningMessageDE"`
	WarningMessageEN string  `json:"warningMessageEN"`
	WelcomeDelay     int     `json:"welcomeDelay"`
	ReminderEnabled  bool    `json:"reminderEnabled"`
	ReminderDelay    int     `json:"reminderDelay"`
	FirstReminder    int     `json:"firstReminder"`
	RepeatInterval   int     `json:"repeatInterval"`
	WarningInterval  int     `json:"warningInterval"`
	PunishAfter      int     `json:"punishAfter"`
	PunishEnabled    bool    `json:"punishEnabled"`
	Message          string  `json:"message"`
}

func ValidName(name string) bool {
	return name == "seeding" || name == "welcome" || name == "squadlead" || name == "mic"
}
func Path(name string) string {
	dir := os.Getenv("MONITOR_CONFIG_DIR")
	if dir == "" {
		dir = "/data/monitors"
	}
	return filepath.Join(dir, name+".json")
}
func Defaults(name string) Config {
	switch name {
	case "seeding":
		return Config{Enabled: true, PlayerLimit: 40, GraceSeconds: 10, ZoneTolerance: 250, Mode: "observe", WarningMessageDE: "SEEDING! Kehre in deinen Bereich zurueck.", WarningMessageEN: "SEEDING! Return to your side."}
	case "welcome":
		return Config{Enabled: true, WelcomeDelay: 10, ReminderEnabled: true, ReminderDelay: 30}
	case "squadlead":
		return Config{Enabled: false, FirstReminder: 5, WarningInterval: 1, PunishAfter: 10}
	case "mic":
		return Config{Enabled: true, FirstReminder: 1, RepeatInterval: 15}
	}
	return Config{}
}

// Legacy seeding values remain the baseline. Explicit panel values override them.
// A legacy panel without mode maps its punishment switch to live/warn_only.
func Load(name string) (Config, error) {
	if !ValidName(name) {
		return Config{}, fmt.Errorf("unbekannter Monitor")
	}
	cfg := Defaults(name)
	data, err := os.ReadFile(Path(name))
	if err != nil && !os.IsNotExist(err) {
		return cfg, err
	}
	var fields map[string]json.RawMessage
	if err == nil {
		if fields, err = objectFields(data); err != nil {
			return cfg, err
		}
	}
	canonical := true
	for _, key := range []string{"enabled", "playerLimit", "graceSeconds", "zoneTolerance", "mode", "sendWarnings", "punishEnabled", "warningMessageDE", "warningMessageEN"} {
		if _, ok := fields[key]; !ok {
			canonical = false
		}
	}
	if name == "seeding" && !canonical {
		path, pathErr := ModuleValue("seeding", "SEEDING_CONFIG_PATH")
		if pathErr != nil {
			return cfg, pathErr
		}
		if path != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return cfg, err
			}
			if _, err = objectFields(data); err != nil {
				return cfg, err
			}
			if err = json.Unmarshal(data, &cfg); err != nil {
				return cfg, err
			}
		}
	}
	if fields != nil {
		if err = json.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
		if name == "seeding" {
			if _, explicit := fields["mode"]; !explicit {
				if _, present := fields["punishEnabled"]; present {
					cfg.Mode = "warn_only"
					if cfg.PunishEnabled {
						cfg.Mode = "live"
					}
				}
			}
		}
	}
	if name == "seeding" {
		normalizeLegacySeedingMessages(&cfg)
	}
	return cfg, Validate(name, cfg)
}

func objectFields(data []byte) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, fmt.Errorf("Konfiguration muss ein JSON-Objekt sein")
	}
	for key, value := range fields {
		if strings.TrimSpace(string(value)) == "null" {
			return nil, fmt.Errorf("Feld %s darf nicht null sein", key)
		}
	}
	return fields, nil
}

func Validate(name string, c Config) error {
	if !ValidName(name) {
		return fmt.Errorf("unbekannter Monitor")
	}
	if name == "seeding" {
		if c.PlayerLimit < 1 || c.PlayerLimit > 100 || c.GraceSeconds < 5 || c.GraceSeconds > 120 || c.ZoneTolerance < 0 || c.ZoneTolerance > 5000 {
			return fmt.Errorf("ungueltige Seeding-Grenzwerte")
		}
		switch c.Mode {
		case "off", "observe", "warn_only", "live":
		default:
			return fmt.Errorf("ungueltiger Betriebsmodus")
		}
		if c.PunishEnabled != (c.Mode == "live") {
			return fmt.Errorf("Bestrafung ist nur im Live-Modus erlaubt und muss dort aktiviert sein")
		}
		if c.SendWarnings && (strings.TrimSpace(c.WarningMessageDE) == "" || strings.TrimSpace(c.WarningMessageEN) == "") {
			return fmt.Errorf("beide Warntexte erforderlich")
		}
	}
	if name == "squadlead" && (c.FirstReminder < 1 || c.FirstReminder > 30 || c.WarningInterval < 1 || c.WarningInterval > 15 || c.PunishAfter <= c.FirstReminder || c.PunishAfter > 60) {
		return fmt.Errorf("ungueltige Squadlead-Zeiten")
	}
	if name == "mic" && (c.FirstReminder < 1 || c.FirstReminder > 30 || c.RepeatInterval < 1 || c.RepeatInterval > 120) {
		return fmt.Errorf("ungueltige Mic-Zeiten")
	}
	if name == "welcome" && (c.WelcomeDelay < 0 || c.WelcomeDelay > 120 || c.ReminderDelay < 0 || c.ReminderDelay > 300) {
		return fmt.Errorf("ungueltige Welcome-Zeiten")
	}
	for _, text := range []string{c.Message, c.WarningMessageDE, c.WarningMessageEN} {
		if len(text) > 4000 || strings.ContainsRune(text, 0) {
			return fmt.Errorf("ungueltiger Nachrichtentext")
		}
	}
	return nil
}

func Version(c Config) string {
	data, _ := json.Marshal(c)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
func Render(text string, c Config) string {
	return strings.NewReplacer("{playerLimit}", fmt.Sprint(c.PlayerLimit), "{graceSeconds}", fmt.Sprint(c.GraceSeconds), "{punishAfter}", fmt.Sprint(c.PunishAfter), "{firstReminder}", fmt.Sprint(c.FirstReminder), "{warningInterval}", fmt.Sprint(c.WarningInterval), "{repeatInterval}", fmt.Sprint(c.RepeatInterval), "{welcomeDelay}", fmt.Sprint(c.WelcomeDelay), "{reminderDelay}", fmt.Sprint(c.ReminderDelay)).Replace(text)
}
func SeedingRules(c Config) string {
	if !c.Enabled || c.Mode == "off" {
		return "[DE] Seeding-Ueberwachung deaktiviert. [EN] Seeding monitoring disabled."
	}
	result := fmt.Sprintf("[DE] Unter %d Spielern: Kampf nur um den mittleren Punkt. Feindgebiet nicht betreten!\n[EN] Below %d players: Fight for the middle objective only. Stay out of enemy territory!", c.PlayerLimit, c.PlayerLimit)
	return result
}

type Status struct {
	Version      string    `json:"version"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Server       string    `json:"server"`
	PID          int       `json:"pid"`
	Config       Config    `json:"config"`
	Error        string    `json:"error,omitempty"`
	Restrictions string    `json:"restrictions,omitempty"`
}

func statusPath(name string) string {
	return filepath.Join(filepath.Dir(Path(name)), "applied", name+".json")
}
func Acknowledge(name string, c Config, loadErr error, restrictions string) {
	s := Status{Version: Version(c), UpdatedAt: time.Now().UTC(), Server: monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")), PID: os.Getpid(), Config: c, Restrictions: restrictions}
	if loadErr != nil {
		s.Error = loadErr.Error()
	}
	data, _ := json.Marshal(s)
	path := statusPath(name)
	if os.MkdirAll(filepath.Dir(path), 0750) != nil {
		return
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".applied-*")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err != nil {
		file.Close()
		return
	}
	if err = file.Close(); err == nil {
		_ = os.Rename(file.Name(), path)
	}
}
func Applied(name string, c Config, now time.Time) (bool, Status) {
	var s Status
	data, err := os.ReadFile(statusPath(name))
	if err != nil || json.Unmarshal(data, &s) != nil {
		return false, s
	}
	fresh := now.Sub(s.UpdatedAt) >= -5*time.Second && now.Sub(s.UpdatedAt) < 20*time.Second
	return fresh && s.Error == "" && s.Version == Version(c) && s.Server == monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")), s
}
