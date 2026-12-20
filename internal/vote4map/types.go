// Package vote4map implements a durable, server-scoped map ballot without ever
// ending a running match. Only the transient map sequence can be reordered.
package vote4map

import (
	"fmt"
	"github.com/Sledro/hllrcon/maps"
	"math"
	"time"
)

type Templates struct {
	Start        string `json:"start"`
	Registered   string `json:"registered"`
	Changed      string `json:"changed"`
	Result       string `json:"result"`
	Insufficient string `json:"insufficient"`
	Unconfirmed  string `json:"unconfirmed"`
	Cancelled    string `json:"cancelled"`
	Invalid      string `json:"invalid"`
	Inactive     string `json:"inactive"`
	Locked       string `json:"locked"`
	Next         string `json:"next"`
}
type Config struct {
	Enabled            bool                 `json:"enabled"`
	MinPlayers         int                  `json:"minPlayers"`
	StartBeforeSeconds int                  `json:"startBeforeSeconds"`
	DurationSeconds    int                  `json:"durationSeconds"`
	Options            int                  `json:"options"`
	ExcludeRecent      int                  `json:"excludeRecent"`
	MinVotes           int                  `json:"minVotes"`
	AllowChanges       bool                 `json:"allowChanges"`
	AllowSeeding       bool                 `json:"allowSeeding"`
	ReminderSeconds    int                  `json:"reminderSeconds"`
	Pool               []string             `json:"pool"` // nil automatically follows the Warfare definitions
	ExcludedUntil      map[string]time.Time `json:"excludedUntil"`
	RoundWeight        float64              `json:"roundWeight"`
	TimeWeight         float64              `json:"timeWeight"`
	NominationWeight   float64              `json:"nominationWeight"`
	Guaranteed         bool                 `json:"guaranteed"`
	Language           string               `json:"language"`
	Messages           map[string]Templates `json:"messages"`
}

func Defaults() Config {
	return Config{Enabled: true, MinPlayers: 40, StartBeforeSeconds: 900, DurationSeconds: 300, Options: 4, ExcludeRecent: 2, MinVotes: 1, AllowChanges: true, ReminderSeconds: 120, RoundWeight: 10, TimeWeight: 1, NominationWeight: 2, Guaranteed: true, Language: "en", ExcludedUntil: map[string]time.Time{}, Messages: map[string]Templates{
		"en": {Start: "REISEGRUPPE REISFELD\nVOTE FOR THE NEXT MAP\n\n{options}\nType !vote 1-{count} in chat.\nVoting ends in {minutes} minutes.", Registered: "Your vote for {map} has been registered.", Changed: "Your vote has been changed to {map}.", Result: "Next map confirmed: {map} ({votes} votes).", Insufficient: "Not enough votes. Normal map rotation continues.", Unconfirmed: "Vote winner: {map}. Next map could not be confirmed; administrators have been notified.", Cancelled: "Map vote cancelled: {reason}", Invalid: "Use !vote 1-{count}.", Inactive: "No map vote is active.", Locked: "Your vote is already registered. Vote changes are disabled.", Next: "Confirmed next map: {map}"},
		"de": {Start: "REISEGRUPPE REISFELD\nWAHL DER NÄCHSTEN KARTE\n\n{options}\nSchreibe !vote 1-{count} in den Chat.\nDie Wahl endet in {minutes} Minuten.", Registered: "Deine Stimme für {map} wurde registriert.", Changed: "Deine Stimme wurde zu {map} geändert.", Result: "Nächste Karte bestätigt: {map} ({votes} Stimmen).", Insufficient: "Zu wenige Stimmen. Die normale Kartenrotation bleibt bestehen.", Unconfirmed: "Gewinner: {map}. Die nächste Karte konnte nicht bestätigt werden; Administratoren wurden informiert.", Cancelled: "Kartenwahl abgebrochen: {reason}", Invalid: "Verwende !vote 1-{count}.", Inactive: "Derzeit läuft keine Kartenwahl.", Locked: "Deine Stimme wurde bereits registriert. Stimmenänderungen sind deaktiviert.", Next: "Bestätigte nächste Karte: {map}"}}}
}
func (c Config) Validate(catalog map[string]Map) error {
	if c.MinPlayers < 0 || c.MinPlayers > 100 || c.StartBeforeSeconds < 60 || c.StartBeforeSeconds > 86400 || c.DurationSeconds < 10 || c.DurationSeconds >= c.StartBeforeSeconds || c.Options < 1 || c.Options > 32 || c.ExcludeRecent < 0 || c.ExcludeRecent > 100 || c.MinVotes < 1 || c.MinVotes > 100 || c.ReminderSeconds < 0 || c.ReminderSeconds > 86400 || (c.ReminderSeconds > 0 && c.ReminderSeconds < 10) {
		return fmt.Errorf("invalid ballot limits")
	}
	for _, v := range []float64{c.RoundWeight, c.TimeWeight, c.NominationWeight} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1000 {
			return fmt.Errorf("invalid priority weights")
		}
	}
	if c.RoundWeight < 1 {
		return fmt.Errorf("roundWeight must be at least 1")
	}
	if c.Language != "en" && c.Language != "de" {
		return fmt.Errorf("language must be en or de")
	}
	seen := map[string]bool{}
	for _, id := range c.Pool {
		if _, ok := catalog[id]; !ok || seen[id] {
			return fmt.Errorf("unknown or duplicate map: %s", id)
		}
		seen[id] = true
	}
	for id := range c.ExcludedUntil {
		if _, ok := catalog[id]; !ok {
			return fmt.Errorf("unknown excluded map: %s", id)
		}
	}
	for _, lang := range []string{"en", "de"} {
		m, ok := c.Messages[lang]
		if !ok {
			return fmt.Errorf("missing templates: %s", lang)
		}
		for _, s := range []string{m.Start, m.Registered, m.Changed, m.Result, m.Insufficient, m.Unconfirmed, m.Cancelled, m.Invalid, m.Inactive, m.Locked, m.Next} {
			if len(s) == 0 || len(s) > 3500 {
				return fmt.Errorf("templates must contain 1..3500 bytes")
			}
		}
	}
	return nil
}

type Map struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mode string `json:"mode"`
}

func Catalog() map[string]Map {
	names := map[string]string{"wdeva_warfare_day": "Van Tuong", "wdevb_warfare_day": "Quang Ngai", "wdevc_warfare_day": "Hue Outskirts", "wdevd_warfare_day": "Dak To Airfield", "wdeve_warfare_day": "Cam Ranh Port", "wdevf_warfare_day": "Thanh Hòa Bridge", "wdevg_warfare_day": "Khe Sanh"}
	result := map[string]Map{}
	for _, id := range maps.List {
		name := names[id]
		if name == "" {
			name = id
		}
		result[id] = Map{id, name, "Warfare"}
	}
	return result
}

type History struct {
	LastPlayed     time.Time `json:"lastPlayed"`
	LastRound      int       `json:"lastRound"`
	Played         int       `json:"played"`
	Wins           int       `json:"wins"`
	Nominations    int       `json:"nominations"`
	LastNominated  time.Time `json:"lastNominated"`
	Misses         int       `json:"misses"`
	VoteShareTotal float64   `json:"voteShareTotal"`
	Results        int       `json:"results"`
}
type Candidate struct {
	Map
	History
	RoundsAgo    int     `json:"roundsAgo"`
	AverageShare float64 `json:"averageShare"`
	Priority     float64 `json:"priority"`
	Status       string  `json:"status"`
	Reason       string  `json:"reason"`
	Eligible     bool    `json:"eligible"`
	Guaranteed   bool    `json:"guaranteed"`
}
type Ballot struct {
	ID           string               `json:"id"`
	Round        string               `json:"round"`
	Candidates   []Candidate          `json:"candidates"`
	Started      time.Time            `json:"started"`
	Ends         time.Time            `json:"ends"`
	Reminder     time.Time            `json:"reminder"`
	Status       string               `json:"status"`
	Winner       string               `json:"winner"`
	Total        int                  `json:"total"`
	Counts       []int                `json:"counts"`
	Attempts     int                  `json:"attempts"`
	RetryAt      time.Time            `json:"retryAt"`
	LastError    string               `json:"lastError"`
	AllowChanges bool                 `json:"allowChanges"`
	MinVotes     int                  `json:"minVotes"`
	AdminNotices map[string]time.Time `json:"adminNotices,omitempty"`
}

// Persisted votes are private; the public Ballot projection never includes IDs.
type State struct {
	Config        Config             `json:"config"`
	Catalog       map[string]Map     `json:"catalog"`
	History       map[string]History `json:"history"`
	RoundNumber   int                `json:"roundNumber"`
	Round         string             `json:"round"`
	Current       string             `json:"current"`
	Recent        []string           `json:"recent"`
	AutoRound     string             `json:"autoRound"`
	Ballot        *Ballot            `json:"ballot"`
	Votes         map[string]int     `json:"votes"`
	LastRemaining *int               `json:"lastRemaining"`
	LastObserved  time.Time          `json:"lastObserved"`
	Next          string             `json:"next"`
}
type Session struct {
	MapID     string `json:"mapId"`
	MapName   string `json:"mapName"`
	GameMode  string `json:"gameMode"`
	Players   int    `json:"playerCount"`
	Remaining *int   `json:"remainingMatchTime"`
}
