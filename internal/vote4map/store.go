package vote4map

import (
	"database/sql"
	"encoding/json"
	"fmt"
	_ "modernc.org/sqlite"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Store struct {
	db     *sql.DB
	server string
}

func Open(path, server string) (*Store, error) {
	if server == "" || path == "" {
		return nil, fmt.Errorf("missing database path or server identity")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uriPath := filepath.ToSlash(abs)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	uri := (&url.URL{Scheme: "file", Path: uriPath}).String() + "?_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL;
 CREATE TABLE IF NOT EXISTS vote4map_state(server TEXT PRIMARY KEY, version INTEGER NOT NULL, payload BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS vote4map_events(id INTEGER PRIMARY KEY,server TEXT NOT NULL,at TEXT NOT NULL,kind TEXT NOT NULL,payload BLOB NOT NULL);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db, server}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Load() (State, error) {
	state := State{Config: Defaults(), Catalog: Catalog(), History: map[string]History{}, Votes: map[string]int{}}
	var data []byte
	var version int
	err := s.db.QueryRow("SELECT version,payload FROM vote4map_state WHERE server=?", s.server).Scan(&version, &data)
	if err == sql.ErrNoRows {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if version != 1 {
		return state, fmt.Errorf("unsupported Vote4Map state version %d", version)
	}
	if err = json.Unmarshal(data, &state); err != nil {
		return state, err
	}
	if state.Catalog == nil || state.History == nil || state.Votes == nil {
		return state, fmt.Errorf("invalid persisted state")
	}
	for id, m := range Catalog() {
		if _, ok := state.Catalog[id]; !ok {
			state.Catalog[id] = m
		}
	}
	return state, state.Config.Validate(state.Catalog)
}
func (s *Store) Save(state State, kind string, payload any) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	event, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT INTO vote4map_state(server,version,payload) VALUES(?,1,?) ON CONFLICT(server) DO UPDATE SET payload=excluded.payload", s.server, data); err != nil {
		return err
	}
	if kind != "" {
		if _, err = tx.Exec("INSERT INTO vote4map_events(server,at,kind,payload) VALUES(?,?,?,?)", s.server, time.Now().UTC().Format(time.RFC3339Nano), kind, event); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Event struct {
	At      string          `json:"at"`
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
}

func (s *Store) Events() ([]Event, error) {
	rows, err := s.db.Query("SELECT at,kind,payload FROM vote4map_events WHERE server=? ORDER BY id DESC LIMIT 100", s.server)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err = rows.Scan(&e.At, &e.Kind, &e.Payload); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
