package monitorconfig

import (
	"os"
	"strings"

	"github.com/Sledro/hllrcon/internal/supervisor"
)

// ModuleValue resolves the same overrides as the suite supervisor. The API
// must use the consumer's paths, rather than its own web-process defaults.
func ModuleValue(module, key string) (string, error) {
	entries, err := supervisor.ReadModuleEnvironment(os.Getenv("REISFELD_MODULE_CONFIG_DIR"), module)
	if err != nil {
		return "", err
	}
	value := os.Getenv(key)
	for _, entry := range entries {
		name, candidate, ok := strings.Cut(entry, "=")
		if ok && name == key {
			value = candidate
		}
	}
	return value, nil
}

func ChatPath() (string, error) {
	path, err := ModuleValue("chat", "CHAT_CONFIG_PATH")
	if err != nil {
		return "", err
	}
	if path == "" {
		path = "/data/chat/chat-config.json"
	}
	return path, nil
}

func normalizeLegacySeedingMessages(c *Config) {
	if c.WarningMessageDE == "SEEDING! Kehre innerhalb von 10 Sekunden in deinen Bereich zurueck, sonst wirst du bestraft!" {
		c.WarningMessageDE = "SEEDING! Kehre innerhalb von {graceSeconds} Sekunden in deinen Bereich zurueck."
	}
	if c.WarningMessageEN == "SEEDING! Return to your side within 10 seconds or you will be punished!" {
		c.WarningMessageEN = "SEEDING! Return to your side within {graceSeconds} seconds."
	}
}
