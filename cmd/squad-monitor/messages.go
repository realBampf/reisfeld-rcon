package main

import "fmt"

// Erste Warnung: sofort bei Erkennung.
func initialSquadWarning() string {
	return `!!! ACHTUNG / WARNING !!!

KEIN SQUADLEAD!
NO SQUAD LEADER!

[DE] Euer Squad hat keinen Anfuehrer!
Einer von euch MUSS die Fuehrung uebernehmen.
Sonst erfolgt in 10 Minuten eine Bestrafung!

[EN] Your squad has no leader!
Someone MUST take command.
Punishment in 10 minutes!

`
}

// Folgewarnung ab Minute 5.
func squadReminder(minutesLeft int) string {
	return fmt.Sprintf(`!!! LETZTE WARNUNG / FINAL WARNING !!!

KEIN SQUADLEAD!
NO SQUAD LEADER!

[DE] SOFORT einen Squadlead bestimmen!
Bestrafung in %d Minute(n)!

[EN] Assign a squad leader NOW!
Punishment in %d minute(s)!`, minutesLeft, minutesLeft)
}

// Nachricht nach Ablauf der Frist.
func squadPunishMessage() string {
	return `KEIN SQUADLEAD / NO SQUAD LEADER

[DE] Trotz mehrfacher Warnungen keine
Squadfuehrung besetzt. Regelverstoss!

[EN] No squad leader after repeated
warnings. Rule violation!`
}

// Regelmaessiger Hinweis fuer aktive Squadleads.
func squadLeaderReminder() string {
	return `!!! SQUADLEAD / OFFICER !!!

[DE] MIKROFONPFLICHT!
Als Squadlead musst du aktiv ueber Voice
mit deinem Squad und anderen Leads kommunizieren.
Kein Mikrofon? Fuehrung bitte abgeben!

[EN] MICROPHONE REQUIRED!
Squad leaders must actively communicate
via voice with their squad and other leaders.
No microphone? Hand over leadership!`
}
