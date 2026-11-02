package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type MonitorConfig struct {
	Enabled         bool   `json:"enabled"`
	PlayerLimit     int    `json:"playerLimit,omitempty"`
	GraceSeconds    int    `json:"graceSeconds,omitempty"`
	ZoneTolerance   int    `json:"zoneTolerance,omitempty"`
	WelcomeDelay    int    `json:"welcomeDelay,omitempty"`
	ReminderDelay   int    `json:"reminderDelay,omitempty"`
	FirstReminder   int    `json:"firstReminder,omitempty"`
	RepeatInterval  int    `json:"repeatInterval,omitempty"`
	WarningInterval int    `json:"warningInterval,omitempty"`
	PunishAfter     int    `json:"punishAfter,omitempty"`
	PunishEnabled   bool   `json:"punishEnabled"`
	Message         string `json:"message,omitempty"`
}

func monitorConfigPath(name string) string {
	dir := os.Getenv("MONITOR_CONFIG_DIR")
	if dir == "" {
		dir = "/data/monitors"
	}
	return filepath.Join(dir, name+".json")
}

func validMonitorName(name string) bool {
	switch name {
	case "seeding", "welcome", "squadlead", "mic":
		return true
	}
	return false
}

func validateMonitorConfig(name string, cfg MonitorConfig) error {
	if name == "seeding" {
		if cfg.PlayerLimit < 1 || cfg.PlayerLimit > 100 {
			return errors.New("Spielerlimit muss zwischen 1 und 100 liegen")
		}
		if cfg.GraceSeconds < 5 || cfg.GraceSeconds > 120 {
			return errors.New("Warn-Countdown muss zwischen 5 und 120 Sekunden liegen")
		}
		if cfg.ZoneTolerance < 0 || cfg.ZoneTolerance > 5000 {
			return errors.New("Grenztoleranz ungueltig")
		}
	}

	if name == "squadlead" {
		if cfg.FirstReminder < 1 || cfg.FirstReminder > 30 {
			return errors.New("Erste Warnung ungueltig")
		}
		if cfg.WarningInterval < 1 || cfg.WarningInterval > 15 {
			return errors.New("Warnintervall ungueltig")
		}
		if cfg.PunishAfter <= cfg.FirstReminder || cfg.PunishAfter > 60 {
			return errors.New("Strafzeitpunkt muss nach der ersten Warnung liegen")
		}
	}

	if name == "mic" {
		if cfg.FirstReminder < 1 || cfg.FirstReminder > 30 {
			return errors.New("Erste Erinnerung ungueltig")
		}
		if cfg.RepeatInterval < 1 || cfg.RepeatInterval > 120 {
			return errors.New("Wiederholungsintervall ungueltig")
		}
	}

	if name == "welcome" {
		if cfg.WelcomeDelay < 0 || cfg.WelcomeDelay > 120 ||
			cfg.ReminderDelay < 0 || cfg.ReminderDelay > 300 {
			return errors.New("Welcome-Verzoegerung ungueltig")
		}
	}

	if len(cfg.Message) > 4000 {
		return errors.New("Nachricht ist zu lang")
	}

	if strings.ContainsRune(cfg.Message, '\x00') {
		return errors.New("Nachricht enthaelt ungueltige Zeichen")
	}

	return nil
}

func (a *API) GetMonitorConfig(c *gin.Context) {
	if _, err := a.getClient(c); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return
	}

	name := c.Param("name")
	if !validMonitorName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unbekannter Monitor"})
		return
	}

	data, err := os.ReadFile(monitorConfigPath(name))
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Noch keine Konfiguration gespeichert"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Konfiguration nicht lesbar"})
		return
	}

	var cfg MonitorConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Konfiguration ungueltig"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"config":  cfg,
		"applied": false,
	})
}

func (a *API) PutMonitorConfig(c *gin.Context) {
	if _, err := a.getClient(c); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return
	}

	name := c.Param("name")
	if !validMonitorName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unbekannter Monitor"})
		return
	}

	var cfg MonitorConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ungueltige JSON-Daten"})
		return
	}

	if err := validateMonitorConfig(name, cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	path := monitorConfigPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Speicherverzeichnis nicht verfuegbar"})
		return
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Serialisierung fehlgeschlagen"})
		return
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".monitor-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Temporaere Datei nicht moeglich"})
		return
	}

	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Schreibfehler"})
		return
	}

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Dateirechte fehlgeschlagen"})
		return
	}

	if err := tmp.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Dateiabschluss fehlgeschlagen"})
		return
	}

	if err := os.Rename(tmp.Name(), path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Speichern fehlgeschlagen: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"saved":   true,
		"applied": false,
		"message": "Konfiguration gespeichert, noch nicht auf den Monitor angewendet",
	})
}
