// Package rewards owns the durable seeding entitlement queue.
package rewards

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db       *sql.DB
	workerMu sync.Mutex
}

type Job struct {
	PlayerName  string `json:"playerName,omitempty"`
	ID          string `json:"id"`
	PlayerID    string `json:"playerId"`
	Phase       string `json:"phase"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"createdAt"`
	ExpiresAt   int64  `json:"expiresAt"`
	Attempts    int    `json:"attempts"`
	NextAttempt int64  `json:"nextAttempt"`
	LastError   string `json:"lastError,omitempty"`
}

type Summary struct {
	Protected        []ProtectedPlayer `json:"protected"`
	Counts           map[string]int    `json:"counts"`
	Recent           []Job             `json:"recent"`
	Tracker          *Tracker          `json:"tracker,omitempty"`
	ObservationError string            `json:"observationError,omitempty"`
}

type ProtectedPlayer struct {
	PlayerID   string `json:"playerId"`
	PlayerName string `json:"playerName,omitempty"`
	Reason     string `json:"reason"`
}

type Tracker struct {
	Phase       string          `json:"phase"`
	MapID       string          `json:"mapId"`
	PlayerLimit int             `json:"playerLimit"`
	Active      bool            `json:"active"`
	LastSeen    int64           `json:"lastSeen"`
	Candidates  map[string]bool `json:"candidates"`
	Warning     string          `json:"warning,omitempty"`
}

func Open(path, serverID string) (*Store, error) {
	if path == "" || serverID == "" {
		return nil, errors.New("reward database path or server identity missing")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String() + "?_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	failed := true
	defer func() {
		if failed {
			db.Close()
		}
	}()
	if _, err = db.Exec("PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON;"); err != nil {
		return nil, err
	}
	var integrity string
	if err = db.QueryRow("PRAGMA quick_check").Scan(&integrity); err != nil || integrity != "ok" {
		return nil, fmt.Errorf("reward database integrity check failed: %s: %v", integrity, err)
	}
	var version int
	if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return nil, err
	}
	if version > 1 {
		return nil, fmt.Errorf("unsupported reward database version %d", version)
	}
	if _, err = db.Exec(`
CREATE TABLE IF NOT EXISTS metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS protected_players (player_id TEXT PRIMARY KEY, reason TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS player_names (player_id TEXT PRIMARY KEY, name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS jobs (
 id TEXT PRIMARY KEY, player_id TEXT NOT NULL, phase TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('pending','dispatching','granted','removing','expired','skipped','review')),
 created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL DEFAULT 0,
 attempts INTEGER NOT NULL DEFAULT 0, next_attempt INTEGER NOT NULL DEFAULT 0,
 last_error TEXT NOT NULL DEFAULT '', UNIQUE(phase,player_id));
CREATE UNIQUE INDEX IF NOT EXISTS one_active_reward_per_player ON jobs(player_id)
 WHERE status IN ('pending','dispatching','granted','removing','review');
PRAGMA user_version=1;`); err != nil {
		return nil, err
	}
	if _, err = db.Exec("INSERT OR IGNORE INTO metadata(key,value) VALUES('server',?)", serverID); err != nil {
		return nil, err
	}
	var existing string
	if err = db.QueryRow("SELECT value FROM metadata WHERE key='server'").Scan(&existing); err != nil || existing != serverID {
		return nil, errors.New("reward database belongs to another server")
	}
	if err = os.Chmod(path, 0600); err != nil {
		return nil, err
	}
	failed = false
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Imported() (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT count(*) FROM metadata WHERE key='legacy_import'").Scan(&count)
	return count == 1, err
}

func (s *Store) RecordObservationError(message string) error {
	_, err := s.db.Exec("INSERT INTO metadata(key,value) VALUES('observation_error',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", message)
	return err
}

func newID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes[:])
}

func validID(id string) bool {
	return id != "" && strings.TrimSpace(id) == id && len(id) <= 128 && !strings.ContainsAny(id, "\x00\r\n\t ")
}

func insertJob(tx *sql.Tx, phase, id string, now time.Time) error {
	if !validID(id) || phase == "" {
		return errors.New("invalid player or phase ID")
	}
	_, err := tx.Exec(`INSERT OR IGNORE INTO jobs(id,player_id,phase,status,created_at) VALUES(?,?,?,'pending',?)`, newID(), id, phase, now.Unix())
	return err
}

func (s *Store) Enqueue(phase string, ids []string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		if err := insertJob(tx, phase, id, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Observe commits the attendance checkpoint and final entitlements together.
// A count mismatch never mutates attendance or consumes the end-of-seeding event.
func (s *Store) Observe(mapID string, count, limit int, approved bool, ids []string, now time.Time) (int, error) {
	if limit < 1 || limit > 100 || count < 0 || count > 100 || mapID == "" {
		return 0, errors.New("invalid seeding snapshot")
	}
	if len(ids) != count {
		return 0, errors.New("player count and player list differ; snapshot skipped")
	}
	present := map[string]bool{}
	for _, id := range ids {
		if !validID(id) || present[id] {
			return 0, errors.New("invalid or duplicate player ID; snapshot skipped")
		}
		present[id] = true
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var encoded string
	tracker := Tracker{Candidates: map[string]bool{}}
	err = tx.QueryRow("SELECT value FROM metadata WHERE key='tracker'").Scan(&encoded)
	if err == nil {
		if err = json.Unmarshal([]byte(encoded), &tracker); err != nil {
			return 0, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if tracker.Candidates == nil {
		return 0, errors.New("invalid attendance checkpoint")
	}
	if !approved || tracker.MapID != mapID || tracker.PlayerLimit != limit {
		tracker = Tracker{MapID: mapID, Candidates: map[string]bool{}}
	}
	tracker.PlayerLimit = limit
	active := approved && count < limit
	if active && !tracker.Active {
		tracker.Phase = newID()
		tracker.Candidates = map[string]bool{}
		tracker.Warning = ""
	}
	if tracker.Active {
		if tracker.LastSeen > now.Unix()+5 || now.Unix()-tracker.LastSeen > 30 {
			for id := range tracker.Candidates {
				tracker.Candidates[id] = false
			}
			tracker.Warning = "Beobachtungsluecke: bisherige Anwesenheit nicht mehr nachweisbar"
		}
		for id := range tracker.Candidates {
			if !present[id] {
				tracker.Candidates[id] = false
			}
		}
	}
	queued := 0
	if active {
		for id := range present {
			if _, known := tracker.Candidates[id]; !known {
				tracker.Candidates[id] = true
			}
		}
	} else if tracker.Active && approved {
		for id, eligible := range tracker.Candidates {
			if eligible && present[id] {
				if err := insertJob(tx, tracker.Phase, id, now); err != nil {
					return 0, err
				}
				queued++
			}
		}
	}
	tracker.Active = active
	tracker.LastSeen = now.Unix()
	tracker.MapID = mapID
	data, err := json.Marshal(tracker)
	if err != nil {
		return 0, err
	}
	if _, err = tx.Exec("INSERT INTO metadata(key,value) VALUES('tracker',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", string(data)); err != nil {
		return 0, err
	}
	return queued, tx.Commit()
}

func (s *Store) Pause() error {
	_, err := s.db.Exec("DELETE FROM metadata WHERE key='tracker'")
	return err
}

func scanJob(scanner interface{ Scan(...any) error }) (Job, error) {
	var job Job
	err := scanner.Scan(&job.ID, &job.PlayerID, &job.Phase, &job.Status, &job.CreatedAt, &job.ExpiresAt, &job.Attempts, &job.NextAttempt, &job.LastError)
	return job, err
}

const jobColumns = "id,player_id,phase,status,created_at,expires_at,attempts,next_attempt,last_error"

func (s *Store) Due(now time.Time) (Job, error) {
	return scanJob(s.db.QueryRow("SELECT "+jobColumns+" FROM jobs WHERE (status='pending' AND next_attempt<=?) OR (status='granted' AND expires_at<=? AND next_attempt<=?) ORDER BY next_attempt,created_at,id LIMIT 1", now.Unix(), now.Unix(), now.Unix()))
}

func (s *Store) Transition(id, from, to, message string, expires, next int64) (bool, error) {
	result, err := s.db.Exec("UPDATE jobs SET status=?,last_error=?,expires_at=?,next_attempt=?,attempts=attempts+1 WHERE id=? AND status=?", to, message, expires, next, id, from)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// RecoverUncertain is only called by the sole worker after taking its OS lock.
// No RCON operation is silently repeated after a crash.
func (s *Store) RecoverUncertain() error {
	_, err := s.db.Exec("UPDATE jobs SET status='review',last_error='Unterbrochener RCON-Auftrag: Ergebnis muss geprueft werden' WHERE status IN ('dispatching','removing')")
	return err
}

func (s *Store) Protected(id string) (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT count(*) FROM protected_players WHERE player_id=?", id).Scan(&count)
	return count > 0, err
}

func (s *Store) Protect(id, reason string) error {
	if !validID(id) {
		return errors.New("invalid protected player ID")
	}
	_, err := s.db.Exec("INSERT INTO protected_players(player_id,reason) VALUES(?,?) ON CONFLICT(player_id) DO UPDATE SET reason=excluded.reason", id, reason)
	return err
}

// Names are display data only. Identity, ownership and entitlement keys always
// remain the stable player ID, including after a name change.
func (s *Store) RememberPlayers(players map[string]string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for id, name := range players {
		name = strings.TrimSpace(name)
		if !validID(id) || name == "" || len(name) > 256 || strings.ContainsAny(name, "\x00\r\n") {
			continue
		}
		if _, err = tx.Exec("INSERT INTO player_names(player_id,name) VALUES(?,?) ON CONFLICT(player_id) DO UPDATE SET name=excluded.name WHERE name<>excluded.name", id, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Summary() (Summary, error) {
	result := Summary{Counts: map[string]int{}, Recent: []Job{}, Protected: []ProtectedPlayer{}}
	rows, err := s.db.Query("SELECT status,count(*) FROM jobs GROUP BY status")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var state string
		var count int
		if err := rows.Scan(&state, &count); err != nil {
			rows.Close()
			return result, err
		}
		result.Counts[state] = count
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()
	rows, err = s.db.Query("SELECT " + jobColumns + " FROM jobs ORDER BY created_at DESC,id LIMIT 50")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			rows.Close()
			return result, err
		}
		result.Recent = append(result.Recent, job)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()
	var encoded string
	if err = s.db.QueryRow("SELECT value FROM metadata WHERE key='tracker'").Scan(&encoded); err == nil {
		var tracker Tracker
		if err = json.Unmarshal([]byte(encoded), &tracker); err != nil {
			return result, err
		}
		result.Tracker = &tracker
	} else if !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	err = s.db.QueryRow("SELECT value FROM metadata WHERE key='observation_error'").Scan(&result.ObservationError)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	rows, err = s.db.Query("SELECT player_id,name FROM player_names")
	if err != nil {
		return result, err
	}
	names := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return result, err
		}
		names[id] = name
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()
	for index := range result.Recent {
		result.Recent[index].PlayerName = names[result.Recent[index].PlayerID]
	}
	rows, err = s.db.Query("SELECT player_id,reason FROM protected_players ORDER BY player_id")
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var player ProtectedPlayer
		if err := rows.Scan(&player.PlayerID, &player.Reason); err != nil {
			return result, err
		}
		player.PlayerName = names[player.PlayerID]
		result.Protected = append(result.Protected, player)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	result.Counts["protected"] = len(result.Protected)
	return result, nil
}

func (s *Store) Jobs() ([]Job, error) {
	rows, err := s.db.Query("SELECT " + jobColumns + " FROM jobs ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []Job{}
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}
