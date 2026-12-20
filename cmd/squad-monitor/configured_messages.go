package main

import (
	"fmt"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"strings"
)

func configuredSquadWarning(cfg SquadLiveConfig, minutesLeft int, first bool) string {
	msg := strings.TrimSpace(monitorconfig.Render(cfg.Message, cfg))
	if !cfg.PunishEnabled {
		if msg == "" {
			msg = "[DE] Euer Squad braucht einen Squadlead! [EN] Your squad needs a leader!"
		}
		return msg + "\n[DE] Automatische Bestrafung deaktiviert. [EN] Automatic punishment disabled."
	}

	if msg == "" {
		if first {
			return initialSquadWarningWithMinutes(minutesLeft)
		}
		return squadReminder(minutesLeft)
	}

	return fmt.Sprintf(
		"%s\n\n[DE] Bestrafung in %d Minute(n)!\n[EN] Punishment in %d minute(s)!",
		msg, minutesLeft, minutesLeft,
	)
}
