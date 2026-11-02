package api

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *API) GetSeedingStatus(c *gin.Context) {
	path := os.Getenv("SEEDING_STATUS_PATH")
	if path == "" {
		path = "/status/status.json"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Seeding-Monitor-Status nicht verfügbar",
		})
		return
	}

	var status map[string]any

	if err := json.Unmarshal(data, &status); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Ungültige Seeding-Statusdaten",
		})
		return
	}

	updated, err := time.Parse(time.RFC3339Nano, func() string {
		value, _ := status["updatedAt"].(string)
		return value
	}())

	if err != nil || time.Since(updated) > 15*time.Second ||
		time.Until(updated) > 5*time.Second {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Seeding-Monitor-Status veraltet",
		})
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, status)
}
