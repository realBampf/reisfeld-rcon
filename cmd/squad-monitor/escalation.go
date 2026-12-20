package main

import "time"

type SquadAction string

const (
	ActionNone    SquadAction = ""
	ActionWarning SquadAction = "warning"
	ActionPunish  SquadAction = "punish"
)

type SquadState struct {
	LeaderlessSince   time.Time
	LastWarning       time.Time
	FirstReminderSent bool
	Punished          bool
}

func (s *SquadState) Update(now time.Time, hasLeader bool) SquadAction {
	return s.UpdateWithConfig(now, hasLeader, SquadLiveConfig{
		FirstReminder:   5,
		WarningInterval: 1,
		PunishAfter:     10,
	})
}

func (s *SquadState) UpdateWithConfig(
	now time.Time,
	hasLeader bool,
	cfg SquadLiveConfig,
) SquadAction {
	if hasLeader {
		*s = SquadState{}
		return ActionNone
	}

	if s.LeaderlessSince.IsZero() {
		s.LeaderlessSince = now
		s.LastWarning = now
		return ActionWarning
	}

	elapsed := now.Sub(s.LeaderlessSince)

	firstReminder := time.Duration(cfg.FirstReminder) * time.Minute
	warningInterval := time.Duration(cfg.WarningInterval) * time.Minute
	punishAfter := time.Duration(cfg.PunishAfter) * time.Minute

	if elapsed >= firstReminder &&
		elapsed < punishAfter &&
		(!s.FirstReminderSent || now.Sub(s.LastWarning) >= warningInterval) {

		s.FirstReminderSent = true
		s.LastWarning = now
		return ActionWarning
	}

	if elapsed >= punishAfter && !s.Punished {
		s.Punished = true
		return ActionPunish
	}

	return ActionNone
}
