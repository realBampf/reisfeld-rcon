package rewards

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

type RCON interface {
	Execute(string, any) (*rcon.Response, error)
}

type VIP struct {
	ID         string  `json:"iD"`
	Comment    *string `json:"comment"`
	Name       string  `json:"name,omitempty"`
	PlayerName string  `json:"playerName,omitempty"`
}

// ParseVIPs accepts only known complete response shapes. A malformed list never
// means an empty list, and duplicate/blank IDs are rejected before any mutation.
func ParseVIPs(body any) (map[string]VIP, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var text string
	if json.Unmarshal(data, &text) == nil {
		data = []byte(text)
	}
	var value struct {
		IDs     *[]string `json:"VipPlayerIds"`
		Players *[]VIP    `json:"vipPlayers"`
	}
	if err = json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	entries := []VIP{}
	if value.IDs != nil {
		for _, id := range *value.IDs {
			entries = append(entries, VIP{ID: id})
		}
	} else if value.Players != nil {
		entries = *value.Players
	} else {
		return nil, errors.New("VIP list missing or null")
	}
	result := map[string]VIP{}
	for _, entry := range entries {
		if !validID(entry.ID) {
			return nil, errors.New("invalid VIP ID")
		}
		if _, exists := result[entry.ID]; exists {
			return nil, errors.New("duplicate VIP ID")
		}
		result[entry.ID] = entry
	}
	return result, nil
}

type Worker struct {
	Store            *Store
	Client           RCON
	Enabled          bool
	Expire           bool
	ProtectionPath   string
	MutationLockPath string
	Now              func() time.Time
}

// Tick handles at most one due player. Each retry is scheduled independently.
// Presence on the game server is deliberately not a prerequisite for a reward.
func (w *Worker) Tick(ctx context.Context) error {
	if !w.Enabled {
		return nil
	}
	if w.Store == nil || w.Client == nil {
		return errors.New("incomplete reward worker")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w.Store.workerMu.Lock()
	defer w.Store.workerMu.Unlock()
	if w.MutationLockPath != "" {
		unlock, err := Lock(ctx, w.MutationLockPath)
		if err != nil {
			return err
		}
		defer unlock()
	}
	now := time.Now().UTC()
	if w.Now != nil {
		now = w.Now().UTC()
	}
	job, err := w.Store.Due(now)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if job.Status == "pending" && now.Unix()-job.CreatedAt > int64((24*time.Hour).Seconds()) {
		_, err = w.Store.Transition(job.ID, "pending", "skipped", "Anspruch ist aelter als 24 Stunden", 0, 0)
		return err
	}
	protected, err := w.Store.Protected(job.PlayerID)
	if err != nil {
		return err
	}
	if w.ProtectionPath != "" {
		ids, err := LoadProtection(w.ProtectionPath)
		if err != nil {
			return fmt.Errorf("VIP protection: %w", err)
		}
		protected = protected || ids[job.PlayerID]
	}
	if protected {
		_, err = w.Store.Transition(job.ID, job.Status, "skipped", "Manuell oder dauerhaft geschuetzter VIP", job.ExpiresAt, 0)
		return err
	}
	if job.Status == "granted" && !w.Expire {
		_, err = w.Store.Transition(job.ID, job.Status, job.Status, "Automatische Entfernung ist deaktiviert", job.ExpiresAt, now.Add(5*time.Minute).Unix())
		return err
	}
	response, err := w.Client.Execute("GetServerInformation", map[string]string{"Name": "vipplayers", "Value": ""})
	if err != nil || response == nil || response.StatusCode != 200 {
		return w.retry(job, now, fmt.Errorf("VIP-Bestandsabfrage fehlgeschlagen: %v", err))
	}
	vips, err := ParseVIPs(response.ContentBody)
	if err != nil {
		return w.retry(job, now, err)
	}
	names := map[string]string{}
	for id, vip := range vips {
		name := vip.Name
		if name == "" {
			name = vip.PlayerName
		}
		names[id] = name
	}
	if err := w.Store.RememberPlayers(names); err != nil {
		return err
	}
	entry, exists := vips[job.PlayerID]
	if job.Status == "pending" {
		if exists {
			_, err = w.Store.Transition(job.ID, "pending", "skipped", "Spieler besitzt bereits VIP; keine Uebernahme", 0, 0)
			return err
		}
		claimed, err := w.Store.Transition(job.ID, "pending", "dispatching", "", 0, 0)
		if err != nil || !claimed {
			return err
		}
		response, err = w.Client.Execute("AddVip", map[string]string{"PlayerId": job.PlayerID, "Comment": rewardComment(job)})
		if err != nil || response == nil {
			return w.review(job, "dispatching", fmt.Sprintf("AddVip-Ergebnis unklar: %v", err))
		}
		if response.StatusCode != 200 {
			return w.retryFrom(job, "dispatching", now, fmt.Errorf("AddVip abgelehnt: Status %d", response.StatusCode))
		}
		_, err = w.Store.Transition(job.ID, "dispatching", "granted", "", now.Add(24*time.Hour).Unix(), 0)
		if err != nil {
			return err
		}
		// A missing/offline player can lose the notification, never the grant.
		_, _ = w.Client.Execute("MessagePlayer", map[string]string{"PlayerId": job.PlayerID, "Message": "[RgR] Danke fuers Seeden! Du hast 24 Stunden VIP erhalten. / Thanks for seeding! You received 24 hours of VIP access."})
		return nil
	}
	if exists && entry.Comment != nil && *entry.Comment != rewardComment(job) {
		_, err = w.Store.Transition(job.ID, "granted", "skipped", "VIP-Kommentar geaendert; manuelle Vergabe bleibt erhalten", job.ExpiresAt, 0)
		return err
	}
	if !exists {
		_, err = w.Store.Transition(job.ID, "granted", "expired", "VIP bereits entfernt", job.ExpiresAt, 0)
		return err
	}
	claimed, err := w.Store.Transition(job.ID, "granted", "removing", "", job.ExpiresAt, 0)
	if err != nil || !claimed {
		return err
	}
	response, err = w.Client.Execute("RemoveVip", map[string]string{"PlayerId": job.PlayerID})
	if err != nil || response == nil {
		return w.review(job, "removing", fmt.Sprintf("RemoveVip-Ergebnis unklar: %v", err))
	}
	if response.StatusCode != 200 {
		return w.retryFrom(job, "removing", now, fmt.Errorf("RemoveVip abgelehnt: Status %d", response.StatusCode))
	}
	_, err = w.Store.Transition(job.ID, "removing", "expired", "", job.ExpiresAt, 0)
	return err
}

func rewardComment(job Job) string {
	if job.Phase == "legacy" {
		return "RgR Seeding Reward 24h"
	}
	return "RgR Seeding Reward 24h [" + job.ID + "]"
}

func (w *Worker) retry(job Job, now time.Time, cause error) error {
	return w.retryFrom(job, job.Status, now, cause)
}
func (w *Worker) retryFrom(job Job, from string, now time.Time, cause error) error {
	state := job.Status
	if job.Attempts >= 8 {
		state = "review"
	}
	delay := time.Duration(1<<min(job.Attempts, 5)) * 10 * time.Second
	_, err := w.Store.Transition(job.ID, from, state, cause.Error(), job.ExpiresAt, now.Add(delay).Unix())
	if err != nil {
		return err
	}
	return cause
}
func (w *Worker) review(job Job, from, message string) error {
	_, err := w.Store.Transition(job.ID, from, "review", message, job.ExpiresAt, 0)
	if err != nil {
		return err
	}
	return errors.New(message)
}

func LoadProtection(path string) (map[string]bool, error) {
	var value struct {
		Version int      `json:"version"`
		Type    string   `json:"type"`
		IDs     []string `json:"protected_player_ids"`
	}
	data, err := readOptional(path, false)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	if value.Version != 1 || value.Type != "reisfeld-permanent-vip-protection" || value.IDs == nil {
		return nil, errors.New("invalid permanent VIP protection file")
	}
	result := map[string]bool{}
	for _, id := range value.IDs {
		if !validID(id) || result[id] {
			return nil, errors.New("invalid protected VIP ID")
		}
		result[id] = true
	}
	return result, nil
}
