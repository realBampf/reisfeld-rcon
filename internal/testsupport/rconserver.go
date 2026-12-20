// Package testsupport provides an in-memory game server for integration tests.
// It never connects to an external game server.
package testsupport

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

type GameServer struct {
	mu          sync.Mutex
	listener    net.Listener
	connections map[net.Conn]bool
	Players     []map[string]any
	VIPs        map[string]string
	started     time.Time
	Demo        bool
	Messages    []map[string]any
}

func (s *GameServer) SetPlayers(players []map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Players = players
}
func (s *GameServer) SentMessages() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.Messages...)
}

func NewGameServer(listener net.Listener) *GameServer {
	server := &GameServer{listener: listener, connections: map[net.Conn]bool{}, VIPs: map[string]string{}, started: time.Now()}
	server.Players = []map[string]any{DemoPlayer("demo-A", "Demo Alpha")}
	go server.serve()
	return server
}

func DemoPlayer(id, name string) map[string]any {
	return map[string]any{"iD": id, "name": name, "team": 1, "role": 1, "platoon": "Alpha", "platoonIndex": 0, "worldPosition": map[string]any{"x": 0, "y": 0, "z": 0}}
}

func (s *GameServer) SetDemo() { s.mu.Lock(); s.Demo = true; s.mu.Unlock() }

func (s *GameServer) Close() {
	s.listener.Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	for conn := range s.connections {
		conn.Close()
	}
}

func (s *GameServer) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.connections[conn] = true
		s.mu.Unlock()
		go s.connection(conn)
	}
}

func (s *GameServer) connection(conn net.Conn) {
	defer func() { conn.Close(); s.mu.Lock(); delete(s.connections, conn); s.mu.Unlock() }()
	var key []byte
	for {
		header := make([]byte, rcon.HeaderSize)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		length := binary.LittleEndian.Uint32(header[8:12])
		if length > 1<<20 {
			return
		}
		body := make([]byte, length)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		body = rcon.XOR(body, key)
		var request rcon.Request
		if json.Unmarshal(body, &request) != nil {
			return
		}
		var responseBody any
		var nextKey []byte
		switch request.Name {
		case "ServerConnect":
			nextKey = []byte{21, 32, 43, 54}
			responseBody = base64.StdEncoding.EncodeToString(nextKey)
		case "Login":
			responseBody = "demo-token"
		default:
			responseBody = s.response(request)
		}
		response, err := json.Marshal(rcon.Response{StatusCode: 200, StatusMessage: "OK", Version: 2, Name: request.Name, ContentBody: responseBody})
		if err != nil {
			return
		}
		response = rcon.XOR(response, key)
		binary.LittleEndian.PutUint32(header[8:12], uint32(len(response)))
		if _, err := conn.Write(append(header, response...)); err != nil {
			return
		}
		if nextKey != nil {
			key = nextKey
		}
	}
}

func (s *GameServer) response(request rcon.Request) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Demo && !strings.HasPrefix(request.Name, "Get") {
		log.Printf("[DEMO][WRITE] %s", request.Name)
	}
	var values map[string]any
	_ = json.Unmarshal([]byte(request.ContentBody), &values)
	if s.Demo && time.Since(s.started) > 20*time.Second && len(s.Players) == 1 {
		for index := 2; index <= 40; index++ {
			s.Players = append(s.Players, DemoPlayer(fmt.Sprintf("demo-%02d", index), fmt.Sprintf("Demo Spieler %02d", index)))
		}
	}
	switch request.Name {
	case "MessagePlayer":
		s.Messages = append(s.Messages, values)
		return "SUCCESS"
	case "GetServerInformation":
		switch values["Name"] {
		case "players":
			return map[string]any{"players": s.Players}
		case "session":
			return map[string]any{"mapId": "wdevd_warfare_day", "mapName": "Dak To Airfield", "gameMode": "Warfare", "playerCount": len(s.Players), "remainingTime": 3500, "alliedScore": 2, "axisScore": 2}
		case "vipplayers":
			entries := []map[string]string{}
			for id, comment := range s.VIPs {
				entries = append(entries, map[string]string{"iD": id, "comment": comment})
			}
			return map[string]any{"vipPlayers": entries}
		default:
			return map[string]any{}
		}
	case "GetAdminLog":
		return ""
	case "AddVip":
		id, _ := values["PlayerId"].(string)
		comment, _ := values["Comment"].(string)
		s.VIPs[id] = comment
		return "SUCCESS"
	case "RemoveVip":
		id, _ := values["PlayerId"].(string)
		delete(s.VIPs, id)
		return "SUCCESS"
	case "GetClientReferenceData":
		return map[string]any{"commands": []any{}}
	default:
		return "SUCCESS"
	}
}
