package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/rewards"
	"github.com/gin-gonic/gin"
)

func (a *API) managedServer(c *gin.Context) (bool, error) {
	client, err := a.getClient(c)
	if err != nil {
		return false, err
	}
	host, port := client.Target()
	return host == os.Getenv("RCON_HOST") && strconv.Itoa(port) == os.Getenv("RCON_PORT"), nil
}

func (a *API) GetOperations(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	managed, err := a.managedServer(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return
	}
	if !managed {
		c.JSON(http.StatusConflict, gin.H{"error": "Diese Betriebsdaten gehoeren zum fest konfigurierten Server. Bitte mit diesem Server verbinden."})
		return
	}
	statuses := []monitoring.Status{}
	for _, name := range monitoring.Names {
		statuses = append(statuses, monitoring.Read(os.Getenv("MONITOR_STATUS_DIR"), name, time.Now()))
	}
	result := gin.H{"updatedAt": time.Now().UTC(), "modules": statuses, "micParent": "squadlead"}
	for _, status := range statuses {
		if status.Name == "rewards" && status.Features != nil && status.Server == monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")) && time.Since(status.UpdatedAt) >= -5*time.Second && time.Since(status.UpdatedAt) < monitoring.StaleAfter {
			result["rewardEnabled"] = status.Features["rewardEnabled"]
			result["expiryEnabled"] = status.Features["expiryEnabled"]
		}
	}
	path := os.Getenv("VIP_REWARD_DB")
	if path == "" {
		result["rewardError"] = "Dauerhafte VIP-Verwaltung ist nicht konfiguriert"
	} else if _, err := os.Stat(path); err != nil {
		result["rewardError"] = "VIP-Datenbank noch nicht verfuegbar"
	} else {
		store, err := rewards.Open(path, monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")))
		if err != nil {
			result["rewardError"] = "VIP-Datenbank kann nicht gelesen werden"
		} else {
			defer store.Close()
			if summary, err := store.Summary(); err != nil {
				result["rewardError"] = "VIP-Auftraege koennen nicht gelesen werden"
			} else {
				result["rewards"] = summary
			}
		}
	}
	c.JSON(http.StatusOK, result)
}

// manualVIPGuard serializes manual actions with the worker and protects the
// selected ID before any manual AddVip/RemoveVip can race with expiry.
func (a *API) manualVIPGuard(c *gin.Context, playerID string) (func(), error) {
	managed, err := a.managedServer(c)
	if err != nil {
		return nil, err
	}
	path := os.Getenv("VIP_REWARD_DB")
	if !managed || path == "" {
		return func() {}, nil
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	unlock, err := rewards.Lock(ctx, path+".mutation.lock")
	if err != nil {
		cancel()
		return nil, err
	}
	store, err := rewards.Open(path, monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")))
	if err != nil {
		unlock()
		cancel()
		return nil, err
	}
	if err = store.Protect(playerID, "Manuelle VIP-Aktion ueber die Verwaltung"); err != nil {
		store.Close()
		unlock()
		cancel()
		return nil, err
	}
	return func() { store.Close(); unlock(); cancel() }, nil
}

func (a *API) protectVIPOrRespond(c *gin.Context, id string) (func(), bool) {
	if _, err := a.getClient(c); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return nil, false
	}
	unlock, err := a.manualVIPGuard(c, id)
	if err != nil {
		status := http.StatusServiceUnavailable
		if errors.Is(err, context.Canceled) {
			status = http.StatusRequestTimeout
		}
		c.JSON(status, gin.H{"error": "Manuelle VIP-Aktion konnte nicht gegen automatische Vergabe abgesichert werden"})
		return nil, false
	}
	return unlock, true
}
