package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

var ErrRewardDryRun = errors.New("VIP-Reward: Dry-Run aktiv")

const seedingVIPMessage = "[RgR] SEEDING REWARD\n" +
	"[DE] Danke fuers Seeden! Du hast 24 Stunden VIP erhalten.\n" +
	"[EN] Thanks for seeding! You have received 24 hours of VIP access."

type RewardRCON interface {
	Execute(command string, body any) (*rcon.Response, error)
}

type RewardGrantController struct {
	PermanentVIPs  map[string]bool
	EnableGrants   bool
	Client         RewardRCON
	Database       *VIPRewardDatabase
	Journal        *VIPGrantJournal
	DatabasePath   string
	JournalPath    string
	ProtectionPath string
}

// Grant ist standardmaessig gesperrt.
// Die Funktion wird noch nicht aus main.go aufgerufen.
func (c *RewardGrantController) Grant(playerID string, now time.Time) error {
	if !c.EnableGrants {
		return ErrRewardDryRun
	}
	if c.PermanentVIPs == nil {
		return errors.New("Permanente VIP-Schutzliste nicht geladen")
	}

	if c.PermanentVIPs[playerID] {
		return errors.New("Spieler besitzt geschuetzten permanenten VIP")
	}

	if playerID == "" {
		return errors.New("Spieler-ID fehlt")
	}

	if c.Client == nil || c.Database == nil || c.Journal == nil ||
		c.DatabasePath == "" || c.JournalPath == "" {
		return errors.New("Reward-Controller unvollstaendig")
	}

	// Do not re-grant someone with an unresolved or historical removal record.
	removalJournal, err := LoadVIPRemovalJournal(filepath.Join(filepath.Dir(c.DatabasePath), "removals.json"))
	if err != nil {
		return fmt.Errorf("Entfernungsjournal unlesbar: %w", err)
	}
	if removalJournal.State(playerID) != "" {
		return fmt.Errorf("Reward-Zyklus fuer %s ist im Entfernungsjournal gesperrt", playerID)
	}

	// Bekannte oder unklare Auftraege niemals erneut ausfuehren.
	for _, entry := range c.Journal.Intents {
		if entry.PlayerID == playerID {
			return fmt.Errorf("Vergabeauftrag fuer %s existiert bereits", playerID)
		}
	}

	for _, entry := range c.Database.Rewards {
		if entry.PlayerID == playerID {
			return fmt.Errorf("Reward fuer %s existiert bereits", playerID)
		}
	}

	response, err := c.Client.Execute(
		"GetServerInformation",
		map[string]string{
			"Name":  "vipplayers",
			"Value": "",
		},
	)
	if err != nil {
		return err
	}
	if response == nil || response.StatusCode != 200 {
		return errors.New("VIP-Bestandsabfrage fehlgeschlagen")
	}

	vipIDs, err := parseVIPIDs(response.ContentBody)
	if err != nil {
		return err
	}

	if vipIDs[playerID] {
		return fmt.Errorf("Spieler %s besitzt bereits VIP", playerID)
	}

	if err := c.Journal.Prepare(playerID, now); err != nil {
		return err
	}
	if err := c.Journal.Save(c.JournalPath); err != nil {
		return fmt.Errorf("Vorbereitung nicht gespeichert: %w", err)
	}

	if err := c.Journal.MarkDispatching(playerID); err != nil {
		return err
	}
	if err := c.Journal.Save(c.JournalPath); err != nil {
		return fmt.Errorf("Dispatching nicht gespeichert: %w", err)
	}

	// Ab hier kann ein RCON-Fehler einen unklaren Zustand bedeuten.
	// In diesem Fall niemals automatisch wiederholen.
	response, err = c.Client.Execute(
		"AddVip",
		map[string]string{
			"PlayerId": playerID,
			"Comment":  "RgR Seeding Reward 24h",
		},
	)
	if err != nil {
		return fmt.Errorf("AddVip unklarer Zustand: %w", err)
	}
	if response == nil || response.StatusCode != 200 {
		return errors.New("AddVip nicht erfolgreich bestaetigt")
	}

	if err := c.Database.RegisterGranted(playerID, now); err != nil {
		return err
	}
	if err := c.Database.Save(c.DatabasePath); err != nil {
		return fmt.Errorf("VIP vergeben, Datenbankfehler: %w", err)
	}

	if err := c.Journal.Confirm(playerID); err != nil {
		return err
	}
	if err := c.Journal.Save(c.JournalPath); err != nil {
		return fmt.Errorf("VIP vergeben, Journalfehler: %w", err)
	}

	// Persoenliche Nachricht erst nach bestaetigter Vergabe.
	notice, err := c.Client.Execute(
		"MessagePlayer",
		map[string]string{
			"PlayerId": playerID,
			"Message":  seedingVIPMessage,
		},
	)
	if err != nil {
		return fmt.Errorf("VIP vergeben, Nachricht fehlgeschlagen: %w", err)
	}
	if notice == nil || notice.StatusCode != 200 {
		return errors.New("VIP vergeben, Nachricht nicht bestaetigt")
	}

	return nil
}

// Expire removes only confirmed, locally managed, expired VIPs. On every call
// the permanent VIP exclusion file is reloaded (fail closed).
func (c *RewardGrantController) Expire(now time.Time) error {
	if !c.EnableGrants {
		return ErrRewardDryRun
	}
	if c.Client == nil || c.Database == nil || c.Journal == nil || c.ProtectionPath == "" || c.DatabasePath == "" || c.JournalPath == "" {
		return errors.New("Reward-Ablaufverwaltung unvollstaendig")
	}
	protected, err := LoadPermanentVIPProtection(c.ProtectionPath)
	if err != nil {
		return fmt.Errorf("VIP-Exclusion nicht lesbar: %w", err)
	}
	c.PermanentVIPs = protected
	removalPath := filepath.Join(filepath.Dir(c.DatabasePath), "removals.json")
	removalJournal, err := LoadVIPRemovalJournal(removalPath)
	if err != nil {
		return fmt.Errorf("Entfernungsjournal unlesbar: %w", err)
	}
	for _, id := range c.Database.ExpiredCandidates(now) {
		if !CanAutomaticallyRemoveVIP(id, c.Database, protected, now) {
			continue
		}
		confirmedGrant := false
		for _, intent := range c.Journal.Intents {
			if intent.PlayerID == id && intent.Status == "confirmed" {
				confirmedGrant = true
			}
		}
		if !confirmedGrant {
			return fmt.Errorf("Entfernung gesperrt: %s ohne bestaetigte Vergabe", id)
		}

		removalState := removalJournal.State(id)
		if removalState == "dispatching" {
			return fmt.Errorf("RemoveVip-Status unklar fuer %s; manuelle Pruefung erforderlich", id)
		}
		if removalState != "confirmed" {
			resp, err := c.Client.Execute("GetServerInformation", map[string]string{"Name": "vipplayers", "Value": ""})
			if err != nil || resp == nil || resp.StatusCode != 200 {
				return fmt.Errorf("VIP-Bestandsabfrage vor Entfernung fehlgeschlagen fuer %s: %v", id, err)
			}
			existing, err := parseVIPIDs(resp.ContentBody)
			if err != nil {
				return err
			}
			if existing[id] {
				// Persist before the RCON command. A crash/timeout becomes an explicit
				// manual-reconciliation case, never an automatic retry.
				if err := removalJournal.Set(id, "dispatching", now); err != nil {
					return err
				}
				if err := removalJournal.Save(removalPath); err != nil {
					return err
				}
				resp, err = c.Client.Execute("RemoveVip", map[string]string{"PlayerId": id})
				if err != nil || resp == nil || resp.StatusCode != 200 {
					return fmt.Errorf("RemoveVip unklar fuer %s, automatisch gesperrt: %v", id, err)
				}
			}
			if err := removalJournal.Set(id, "confirmed", now); err != nil {
				return err
			}
			if err := removalJournal.Save(removalPath); err != nil {
				return fmt.Errorf("Entfernung bestaetigt, Journal nicht gespeichert: %w", err)
			}
		}

		// Idempotent cleanup: after confirmed removal, never call RemoveVip again.
		updated := *c.Database
		updated.Rewards = make([]VIPReward, 0, len(c.Database.Rewards))
		for _, r := range c.Database.Rewards {
			if r.PlayerID != id {
				updated.Rewards = append(updated.Rewards, r)
			}
		}
		if err := updated.Save(c.DatabasePath); err != nil {
			return fmt.Errorf("VIP entfernt, Datenbank nicht aktualisiert: %w", err)
		}
		*c.Database = updated
		updatedJournal := *c.Journal
		updatedJournal.Intents = make([]VIPGrantIntent, 0, len(c.Journal.Intents))
		for _, intent := range c.Journal.Intents {
			if intent.PlayerID != id {
				updatedJournal.Intents = append(updatedJournal.Intents, intent)
			}
		}
		if err := updatedJournal.Save(c.JournalPath); err != nil {
			return fmt.Errorf("VIP entfernt, Vergabejournal nicht aktualisiert: %w", err)
		}
		*c.Journal = updatedJournal
		// Keep the confirmed removal record for fail-closed audit/reconciliation.
	}
	return nil
}
