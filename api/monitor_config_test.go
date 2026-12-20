package api

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"github.com/Sledro/hllrcon/session"
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPanelSaveRuntimeConsumptionAndAcknowledgement(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := testsupport.NewGameServer(listener)
	defer server.Close()
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	t.Setenv("RCON_HOST", host)
	t.Setenv("RCON_PORT", portText)
	manager := session.NewManager(time.Hour)
	sess, err := manager.Create(host, port, "test", 1, 1<<20, 10<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Remove(sess.ID)
	api := NewAPI(manager, "test", "test", "test", false, RCONConfig{DialTimeout: 1, MaxRequestSize: 1 << 20, MaxResponseSize: 10 << 20})
	router := gin.New()
	router.GET("/monitors/:name/config", api.GetMonitorConfig)
	router.PUT("/monitors/:name/config", api.PutMonitorConfig)
	router.GET("/chat/config", api.GetChatConfig)
	router.PUT("/chat/config", api.PutChatConfig)
	request := func(method, name, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/monitors/"+name+"/config", strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "hll_session", Value: sess.ID})
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	for _, name := range []string{"seeding", "welcome", "squadlead", "mic"} {
		cfg := monitorconfig.Defaults(name)
		cfg.Enabled = true
		if name == "seeding" {
			cfg.PlayerLimit = 55
			cfg.GraceSeconds = 25
			cfg.Mode = "warn_only"
			cfg.SendWarnings = true
		}
		data, _ := json.Marshal(cfg)
		response := request("PUT", name, string(data))
		if response.Code != 200 {
			t.Fatal(name, response.Code, response.Body.String())
		}
		var result struct {
			Applied bool          `json:"applied"`
			Config  MonitorConfig `json:"config"`
		}
		if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Applied {
			t.Fatal("save claimed runtime confirmation", err)
		}
		runtime, err := monitorconfig.Load(name)
		if err != nil || runtime != cfg {
			t.Fatalf("%s runtime=%+v err=%v", name, runtime, err)
		}
		monitorconfig.Acknowledge(name, runtime, nil, "")
		response = request("GET", name, "")
		_ = json.Unmarshal(response.Body.Bytes(), &result)
		if !result.Applied {
			t.Fatal("matching runtime not confirmed", name, response.Body.String())
		}
	}
	before, _ := os.ReadFile(monitorconfig.Path("seeding"))
	if response := request("PUT", "seeding", `{"playerLimit":0}`); response.Code != 400 {
		t.Fatal(response.Code, response.Body.String())
	}
	after, _ := os.ReadFile(monitorconfig.Path("seeding"))
	if string(before) != string(after) {
		t.Fatal("invalid write replaced configuration")
	}
	// Chat must edit the imported consumer file, not the web process's default.
	runtimeDir := t.TempDir()
	t.Setenv("REISFELD_MODULE_CONFIG_DIR", runtimeDir)
	importedChat := filepath.Join(t.TempDir(), "imported-chat.json")
	fallbackChat := filepath.Join(t.TempDir(), "fallback-chat.json")
	t.Setenv("CHAT_CONFIG_PATH", fallbackChat)
	moduleData, _ := json.Marshal(map[string]string{"CHAT_CONFIG_PATH": importedChat})
	if err = os.WriteFile(filepath.Join(runtimeDir, "chat.json"), moduleData, 0600); err != nil {
		t.Fatal(err)
	}
	initial := `{"commands":{"seed":{"enabled":true,"reply":"IMPORTED","cooldownSeconds":30}}}`
	if err = os.WriteFile(importedChat, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(fallbackChat, []byte(`{"untouched":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	chatRequest := func(method, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/chat/config", strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "hll_session", Value: sess.ID})
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Reisfeld-Config-Write", "confirm")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	if response := chatRequest("GET", ""); response.Code != 200 || !strings.Contains(response.Body.String(), "IMPORTED") {
		t.Fatal(response.Code, response.Body.String())
	}
	if response := chatRequest("PUT", strings.ReplaceAll(initial, "IMPORTED", "CHANGED")); response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	updated, _ := os.ReadFile(importedChat)
	untouched, _ := os.ReadFile(fallbackChat)
	if !strings.Contains(string(updated), "CHANGED") || string(untouched) != `{"untouched":true}` {
		t.Fatal("wrong chat file changed")
	}
	t.Setenv("RCON_HOST", "another-server")
	if response := request("PUT", "seeding", `{"playerLimit":60}`); response.Code != 409 {
		t.Fatal("wrong server accepted", response.Code)
	}
}
