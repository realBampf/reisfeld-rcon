package main

const seedingWelcomeMessage = `================================
       SEEDING AKTIV!
       SEEDING ACTIVE!
================================

[DE] ACHTUNG: EINGESCHRAENKTER KAMPFBEREICH!

Bis zum Erreichen des Spielerlimits:
- Kampf nur um den mittleren Punkt!
- Feindliche Kartenseite nicht betreten!
- Bei Regelverstoss: Warnung und Bestrafung!

[EN] ATTENTION: RESTRICTED COMBAT AREA!

Until the player limit is reached:
- Fight for the middle objective only!
- Do not enter enemy territory!
- Violations may result in punishment!

================================`

func welcomeMessageForSeeding(active bool) string {
	if active {
		return welcomeMessage + "\n\n" + seedingWelcomeMessage
	}
	return welcomeMessage
}
