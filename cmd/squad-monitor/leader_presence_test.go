package main

import "testing"

func TestLeaderPresence(t *testing.T) {
	t.Run("Neuer Squad ohne Officer", func(t *testing.T) {
		var state LeaderPresence

		if !state.ConfirmLeaderless(false) {
			t.Fatal("Neuer fuehrungsloser Squad muss sofort erkannt werden")
		}
	})

	t.Run("Kurzzeitiger Officer-Ausfall", func(t *testing.T) {
		var state LeaderPresence

		state.ConfirmLeaderless(true)

		if state.ConfirmLeaderless(false) {
			t.Fatal("Erste fehlende Officer-Abfrage darf nicht ausloesen")
		}

		if !state.ConfirmLeaderless(false) {
			t.Fatal("Zweite fehlende Officer-Abfrage muss ausloesen")
		}
	})

	t.Run("Officer kehrt zurueck", func(t *testing.T) {
		var state LeaderPresence

		state.ConfirmLeaderless(true)
		state.ConfirmLeaderless(false)
		state.ConfirmLeaderless(true)

		if state.ConfirmLeaderless(false) {
			t.Fatal("Nach Rueckkehr muss der Zaehler zurueckgesetzt sein")
		}
	})

	t.Run("Fuehrungsloser Squad bleibt fuehrungslos", func(t *testing.T) {
		var state LeaderPresence

		if !state.ConfirmLeaderless(false) {
			t.Fatal("Sofortige Erkennung erwartet")
		}

		if !state.ConfirmLeaderless(false) {
			t.Fatal("Bestehender fuehrungsloser Squad muss erkannt bleiben")
		}
	})
}
