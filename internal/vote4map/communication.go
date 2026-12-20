package vote4map

import (
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"
)

// MessageAllPlayers and its Message field are advertised by the actual Vietnam
// server via GetDisplayableCommands/GetClientReferenceData. Keep ServerBroadcast
// separate: the admin channel's HUD placement is controlled by the game client.
// No welcome-message changes or guessed message-type parameters are used.
func (e *Engine) processAdminNotices(now time.Time) error {
	b := e.state.Ballot
	// Existing ballots from before this communication feature are not replayed.
	if b == nil || b.AdminNotices == nil || b.Round != e.state.Round {
		return nil
	}
	due := []string{}
	text := ""
	if b.Status == "active" {
		if !now.Before(b.Ends) {
			return nil
		}
		milestones := []struct {
			name string
			at   time.Time
		}{
			{"start", b.Started},
			{"after_two_minutes", b.Started.Add(2 * time.Minute)},
			{"last_minute", b.Ends.Add(-time.Minute)},
		}
		for _, m := range milestones {
			if m.name != "start" && (!m.at.After(b.Started) || !m.at.Before(b.Ends)) {
				continue
			}
			if _, sent := b.AdminNotices[m.name]; !sent && !now.Before(m.at) {
				due = append(due, m.name)
			}
		}
		if len(due) > 0 {
			text = e.adminBallotText(b, now)
		}
	} else if b.Status == "pending" || b.Status == "completed" || b.Status == "error" {
		if _, sent := b.AdminNotices["result"]; !sent {
			due = append(due, "result")
			text = e.adminResultText(b)
		}
	}
	if len(due) == 0 {
		return nil
	}
	// Persist claims before dispatch. A lost response must not trigger repeated
	// pop-ups after reconnect/restart. Coalesce coincident/overdue milestones.
	for _, name := range due {
		b.AdminNotices[name] = now
	}
	event := map[string]any{"ballot": b.ID, "milestones": due}
	if err := e.save("admin_notice_attempt", event); err != nil {
		return err
	}
	if _, err := execute(e.client, "MessageAllPlayers", map[string]string{"Message": text}); err != nil {
		slog.Warn("[VOTE4MAP-RCON] admin notice failed", "error", err)
		return e.save("admin_notice_failed", map[string]any{"ballot": b.ID, "milestones": due, "error": err.Error()})
	}
	return e.save("admin_notice_sent", event)
}

func (e *Engine) adminBallotText(b *Ballot, now time.Time) string {
	de := e.state.Config.Language == "de"
	title := "VOTE FOR THE NEXT MAP"
	if de {
		title = "WAHL DER NÄCHSTEN KARTE"
	}
	lines := []string{"REISEGRUPPE REISFELD", title, ""}
	for i, c := range b.Candidates {
		lines = append(lines, fmt.Sprintf("[%d] %s", i+1, c.Name))
	}
	seconds := int(math.Ceil(b.Ends.Sub(now).Seconds()))
	if seconds < 0 {
		seconds = 0
	}
	if de {
		lines = append(lines, "", fmt.Sprintf("Schreibe !vote 1-%d in den Chat.", len(b.Candidates)), "!votes zeigt den aktuellen Stimmenstand.", fmt.Sprintf("Verbleibende Wahlzeit: %d:%02d", seconds/60, seconds%60))
	} else {
		lines = append(lines, "", fmt.Sprintf("Type !vote 1-%d in chat.", len(b.Candidates)), "!votes shows the current standings.", fmt.Sprintf("Voting ends in %d:%02d", seconds/60, seconds%60))
	}
	return strings.Join(lines, "\n")
}

func (e *Engine) adminResultText(b *Ballot) string {
	de := e.state.Config.Language == "de"
	title := "MAP VOTE RESULT"
	if de {
		title = "ERGEBNIS DER KARTENWAHL"
	}
	lines := []string{"REISEGRUPPE REISFELD", title, ""}
	if b.Winner != "" {
		label := "Vote winner"
		if de {
			label = "Wahlsieger"
		}
		lines = append(lines, label+": "+e.name(b.Winner), "")
	}
	for i, c := range b.Candidates {
		count := 0
		if i < len(b.Counts) {
			count = b.Counts[i]
		}
		share := 0.0
		if b.Total > 0 {
			share = float64(count) * 100 / float64(b.Total)
		}
		label := "votes"
		if de {
			label = "Stimmen"
		}
		lines = append(lines, fmt.Sprintf("[%d] %s: %d %s (%.1f%%)", i+1, c.Name, count, label, share))
	}
	if de {
		lines = append(lines, "", fmt.Sprintf("Gültige Stimmen: %d", b.Total))
	} else {
		lines = append(lines, "", fmt.Sprintf("Valid votes: %d", b.Total))
	}
	switch {
	case b.Winner == "":
		if de {
			lines = append(lines, "Mindeststimmenzahl nicht erreicht. Die normale Rotation bleibt bestehen.")
		} else {
			lines = append(lines, "Minimum votes not reached. Normal map rotation continues.")
		}
	case b.Status == "completed" && e.state.Next == b.Winner:
		if de {
			lines = append(lines, "Bestätigte nächste Karte: "+e.name(b.Winner))
		} else {
			lines = append(lines, "Confirmed next map: "+e.name(b.Winner))
		}
	case !e.allowWrites:
		if de {
			lines = append(lines, "Nur Wahlergebnis: Mapsequence-Schreibzugriff gesperrt.", "Die normale Rotation bleibt unverändert.")
		} else {
			lines = append(lines, "Voting result only: mapsequence writes are disabled.", "Normal map rotation remains unchanged.")
		}
	default:
		if de {
			lines = append(lines, "Die nächste Karte ist noch nicht bestätigt.")
		} else {
			lines = append(lines, "The next map has not been confirmed.")
		}
	}
	return strings.Join(lines, "\n")
}
