package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/gin-gonic/gin"
)

type ChatCommandConfig struct {
	Enabled         bool   `json:"enabled"`
	Reply           string `json:"reply"`
	CooldownSeconds int    `json:"cooldownSeconds"`
}

type ChatConfig struct {
	Commands map[string]ChatCommandConfig `json:"commands"`
}

var chatNamePattern = regexp.MustCompile(
	`^[a-z][a-z0-9_-]{0,31}$`,
)

func chatConfigFile() (string, error) { return monitorconfig.ChatPath() }

func validateChatConfig(cfg ChatConfig) error {
	if len(cfg.Commands) < 1 || len(cfg.Commands) > 50 {
		return errors.New("1 bis 50 Befehle erforderlich")
	}

	if _, exists := cfg.Commands["report"]; exists {
		return errors.New("report ist ein reservierter Alias")
	}

	for name, command := range cfg.Commands {
		if !chatNamePattern.MatchString(name) {
			return errors.New("Ungueltiger Befehlsname: " + name)
		}

		if command.CooldownSeconds < 0 ||
			command.CooldownSeconds > 3600 {
			return errors.New("Ungueltiger Cooldown: " + name)
		}

		if len(command.Reply) > 1000 ||
			strings.ContainsRune(command.Reply, 0) {
			return errors.New("Ungueltiger Antworttext: " + name)
		}

		if name == "admin" {
			if command.CooldownSeconds < 30 {
				return errors.New("Admin-Cooldown mindestens 30 Sekunden")
			}
		} else if command.Enabled &&
			strings.TrimSpace(command.Reply) == "" {
			return errors.New("Antworttext fehlt: " + name)
		}
	}

	return nil
}

func (a *API) GetChatConfig(c *gin.Context) {
	if !a.requireMonitorServer(c) {
		return
	}

	path, err := chatConfigFile()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Chat-Modulkonfiguration ungueltig"})
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Chat-Konfiguration nicht lesbar",
		})
		return
	}

	var cfg ChatConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Chat-Konfiguration enthaelt ungueltiges JSON",
		})
		return
	}

	if err := validateChatConfig(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gespeicherte Konfiguration ungueltig",
		})
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, cfg)
}

func (a *API) PutChatConfig(c *gin.Context) {
	if !a.requireMonitorServer(c) {
		return
	}

	if c.GetHeader("X-Reisfeld-Config-Write") != "confirm" && c.GetHeader("X-BAMPF-Config-Write") != "confirm" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Schreibbestaetigung fehlt",
		})
		return
	}

	// Schutz vor browserbasierten Cross-Site-Schreibzugriffen.
	if origin := c.GetHeader("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil ||
			parsed.Host != c.Request.Host ||
			(parsed.Scheme != "https" && parsed.Scheme != "http") {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Unerlaubte Anfrageherkunft",
			})
			return
		}
	}

	if !strings.HasPrefix(
		strings.ToLower(c.GetHeader("Content-Type")),
		"application/json",
	) {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{
			"error": "JSON erforderlich",
		})
		return
	}

	decoder := json.NewDecoder(
		io.LimitReader(c.Request.Body, 65537),
	)
	decoder.DisallowUnknownFields()

	var cfg ChatConfig
	if err := decoder.Decode(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Ungueltige JSON-Konfiguration",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unerwartete weitere JSON-Daten",
		})
		return
	}

	if err := validateChatConfig(cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	path, pathErr := chatConfigFile()
	if pathErr != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Chat-Modulkonfiguration ungueltig"})
		return
	}
	directory := filepath.Dir(path)

	// Das Zielverzeichnis muss bereits vom Administrator
	// eingerichtet worden sein.
	if _, err := os.Stat(directory); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Konfigurationsverzeichnis fehlt",
		})
		return
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "JSON-Kodierung fehlgeschlagen",
		})
		return
	}

	temp, err := os.CreateTemp(directory, ".chat-config-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Konfiguration nicht beschreibbar",
		})
		return
	}

	defer os.Remove(temp.Name())

	if err := temp.Chmod(0644); err != nil {
		temp.Close()
		c.JSON(500, gin.H{"error": "Dateirechte fehlgeschlagen"})
		return
	}

	if _, err := temp.Write(append(data, '\n')); err != nil {
		temp.Close()
		c.JSON(500, gin.H{"error": "Schreiben fehlgeschlagen"})
		return
	}

	if err := temp.Sync(); err != nil {
		temp.Close()
		c.JSON(500, gin.H{"error": "Speichern fehlgeschlagen"})
		return
	}

	if err := temp.Close(); err != nil {
		c.JSON(500, gin.H{"error": "Dateiabschluss fehlgeschlagen"})
		return
	}

	if err := os.Rename(temp.Name(), path); err != nil {
		c.JSON(500, gin.H{"error": "Dateiaustausch fehlgeschlagen"})
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"saved":   true,
		"message": "Konfiguration gespeichert",
	})
}
