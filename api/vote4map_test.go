package api

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"github.com/Sledro/hllrcon/internal/vote4map"
	"github.com/Sledro/hllrcon/session"
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestVote4MapRequiresManagedSessionAndKeepsSimulationIsolated(t *testing.T) {
	manager := sessionForVote4Map(t)
	handler := NewAPI(manager.manager, "test", "test", "test", false, RCONConfig{})
	store, err := vote4map.Open(filepath.Join(t.TempDir(), "vote.sqlite"), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	engine, err := vote4map.New(store, nil, false, "")
	if err != nil {
		t.Fatal(err)
	}
	handler.SetVote4Map(engine)
	router := gin.New()
	router.GET("/vote", handler.GetVote4Map)
	router.POST("/vote/actions", handler.Vote4MapAction)
	request := httptest.NewRequest("GET", "/vote", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatal("unauthenticated status", response.Code)
	}
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: manager.cookie})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	var snapshot map[string]any
	if json.Unmarshal(response.Body.Bytes(), &snapshot) != nil || snapshot["sequenceWritesAllowed"] != false {
		t.Fatal("snapshot")
	}
	request = httptest.NewRequest("POST", "/vote/actions", strings.NewReader(`{"action":"simulate","simulatedVotes":[1,2,2]}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: manager.cookie})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"total":3`) {
		t.Fatal(response.Code, response.Body.String())
	}
	request = httptest.NewRequest("POST", "/vote/actions", strings.NewReader(`{"action":"reset"}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: manager.cookie})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 409 {
		t.Fatal("unconfirmed reset accepted")
	}
	t.Setenv("RCON_HOST", "another-server")
	request = httptest.NewRequest("GET", "/vote", nil)
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: manager.cookie})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 409 {
		t.Fatal("foreign server accepted")
	}
}

type voteSession struct {
	manager *session.Manager
	cookie  string
}

func sessionForVote4Map(t *testing.T) voteSession {
	t.Helper()
	gin.SetMode(gin.TestMode)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := testsupport.NewGameServer(listener)
	t.Cleanup(server.Close)
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	t.Setenv("RCON_HOST", host)
	t.Setenv("RCON_PORT", portText)
	manager := session.NewManager(time.Hour)
	sess, err := manager.Create(host, port, "test", 1, 1<<20, 10<<20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { manager.Remove(sess.ID) })
	return voteSession{manager, sess.ID}
}
