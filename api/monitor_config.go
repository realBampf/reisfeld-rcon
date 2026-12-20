package api

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type MonitorConfig = monitorconfig.Config

func monitorConfigPath(name string) string { return monitorconfig.Path(name) }
func validMonitorName(name string) bool    { return monitorconfig.ValidName(name) }
func validateMonitorConfig(name string, c MonitorConfig) error {
	return monitorconfig.Validate(name, c)
}
func monitorConfigResponse(name string, cfg MonitorConfig) gin.H {
	applied, status := monitorconfig.Applied(name, cfg, time.Now())
	return gin.H{"config": cfg, "version": monitorconfig.Version(cfg), "applied": applied, "runtime": status}
}

func (a *API) requireMonitorServer(c *gin.Context) bool {
	managed, err := a.managedServer(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return false
	}
	if !managed {
		c.JSON(http.StatusConflict, gin.H{"error": "Monitorsteuerung gehoert zum fest konfigurierten Server"})
		return false
	}
	return true
}
func (a *API) GetMonitorConfig(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !a.requireMonitorServer(c) {
		return
	}
	name := c.Param("name")
	if !validMonitorName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unbekannter Monitor"})
		return
	}
	cfg, err := monitorconfig.Load(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, monitorConfigResponse(name, cfg))
}
func (a *API) PutMonitorConfig(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !a.requireMonitorServer(c) {
		return
	}
	name := c.Param("name")
	if !validMonitorName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unbekannter Monitor"})
		return
	}
	cfg, err := monitorconfig.Load(name)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Bestehende Konfiguration ungueltig: " + err.Error()})
		return
	}
	var fields map[string]json.RawMessage
	if err = c.ShouldBindJSON(&fields); err != nil || fields == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ungueltige JSON-Daten"})
		return
	}
	data, _ := json.Marshal(fields)
	for key, value := range fields {
		if string(value) == "null" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Feld darf nicht null sein: " + key})
			return
		}
	}
	if err = json.Unmarshal(data, &cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ungueltige Feldtypen"})
		return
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
	if err = validateMonitorConfig(name, cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	path := monitorConfigPath(name)
	if err = os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Speicherverzeichnis nicht verfuegbar"})
		return
	}
	data, _ = json.MarshalIndent(cfg, "", "  ")
	file, err := os.CreateTemp(filepath.Dir(path), ".monitor-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Temporaere Datei nicht moeglich"})
		return
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Speichern fehlgeschlagen: " + err.Error()})
		return
	}
	result := monitorConfigResponse(name, cfg)
	result["saved"] = true
	result["message"] = "Gespeichert. Warte auf Rueckmeldung des laufenden Monitors."
	c.JSON(http.StatusOK, result)
}
