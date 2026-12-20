package api

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/rewards"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"github.com/Sledro/hllrcon/session"
	"github.com/gin-gonic/gin"
)

func TestRewardModeUsesWorkerFeedbackInsteadOfWebEnvironment(t *testing.T) {
	router, cookie, _ := testOperationsAPI(t)
	t.Setenv("VIP_REWARD_ENABLE", "false")
	reporter := monitoring.NewReporter("rewards")
	reporter.SetFeatures(map[string]bool{"rewardEnabled": true, "expiryEnabled": false})
	reporter.Set("ok", "test", nil)
	request := httptest.NewRequest("GET", "/operations", nil)
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: cookie})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var result struct {
		RewardEnabled *bool `json:"rewardEnabled"`
		ExpiryEnabled *bool `json:"expiryEnabled"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.RewardEnabled == nil || !*result.RewardEnabled || result.ExpiryEnabled == nil || *result.ExpiryEnabled {
		t.Fatalf("worker mode lost: %s %v", response.Body.String(), err)
	}
}

func testOperationsAPI(t *testing.T) (*gin.Engine, string, *rewards.Store) {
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
	t.Setenv("MONITOR_STATUS_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "rewards.db")
	t.Setenv("VIP_REWARD_DB", path)
	store, err := rewards.Open(path, monitoring.ServerID(host, portText))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	manager := session.NewManager(time.Hour)
	sess, err := manager.Create(host, port, "test", 1, 1<<20, 10<<20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { manager.Remove(sess.ID) })
	api := NewAPI(manager, "test", "test", "test", false, RCONConfig{DialTimeout: 1, MaxRequestSize: 1 << 20, MaxResponseSize: 10 << 20})
	router := gin.New()
	router.GET("/operations", api.GetOperations)
	router.POST("/vips", api.AddVIP)
	return router, sess.ID, store
}

func TestOperationsRequiresLoginAndMatchingServer(t *testing.T) {
	router, cookie, _ := testOperationsAPI(t)
	request := httptest.NewRequest("GET", "/operations", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", response.Code)
	}
	request = httptest.NewRequest("GET", "/operations", nil)
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: cookie})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
	var body struct {
		Modules []monitoring.Status `json:"modules"`
		Rewards rewards.Summary     `json:"rewards"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || len(body.Modules) != 6 {
		t.Fatalf("body=%s err=%v", response.Body, err)
	}
	t.Setenv("RCON_HOST", "another-server")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("wrong server status=%d", response.Code)
	}
}

func TestManualVIPActionProtectsIDBeforeRCONMutation(t *testing.T) {
	router, cookie, store := testOperationsAPI(t)
	request := httptest.NewRequest("POST", "/vips", strings.NewReader(`{"player_id":"manual-A","comment":"permanent"}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: "hll_session", Value: cookie})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
	protected, err := store.Protected("manual-A")
	if err != nil || !protected {
		t.Fatalf("protected=%t err=%v", protected, err)
	}
}
