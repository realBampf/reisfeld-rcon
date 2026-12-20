package api

import (
	"github.com/Sledro/hllrcon/internal/vote4map"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

func (a *API) SetVote4Map(engine *vote4map.Engine) { a.vote4map = engine }
func (a *API) vote4mapAccess(c *gin.Context) bool {
	managed, err := a.managedServer(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "RCON-Anmeldung erforderlich"})
		return false
	}
	if !managed {
		c.JSON(http.StatusConflict, gin.H{"error": "Vote4Map gehört zum fest konfigurierten Suite-Server"})
		return false
	}
	if a.vote4map == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Vote4Map nicht verfügbar. RCON-Umgebung und persistente Datenbank prüfen."})
		return false
	}
	return true
}
func (a *API) GetVote4Map(c *gin.Context) {
	if !a.vote4mapAccess(c) {
		return
	}
	c.Header("Cache-Control", "no-store")
	snapshot, err := a.vote4map.Snapshot(time.Now().UTC())
	if err != nil {
		c.JSON(503, gin.H{"error": "Vote4Map-Historie nicht lesbar"})
		return
	}
	c.JSON(200, snapshot)
}
func (a *API) Vote4MapAction(c *gin.Context) {
	if !a.vote4mapAccess(c) {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	var action vote4map.Action
	if err := c.ShouldBindJSON(&action); err != nil {
		c.JSON(400, gin.H{"error": "Ungültige Vote4Map-Aktion"})
		return
	}
	result, err := a.vote4map.Action(action, time.Now().UTC())
	if err != nil {
		c.JSON(409, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"status": "ok", "result": result})
}
