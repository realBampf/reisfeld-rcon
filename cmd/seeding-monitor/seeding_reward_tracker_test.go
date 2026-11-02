package main

import (
	"reflect"
	"testing"
)

func TestSeedingRewardAllStay(t *testing.T) {
	tracker := NewSeedingRewardTracker()

	tracker.Observe([]string{"A", "B"})
	tracker.Observe([]string{"A", "B", "C"})

	got := tracker.Eligible([]string{"A", "B", "C"})
	want := []string{"A", "B", "C"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestSeedingRewardDisconnect(t *testing.T) {
	tracker := NewSeedingRewardTracker()

	tracker.Observe([]string{"A", "B"})
	tracker.Observe([]string{"A"})
	tracker.Observe([]string{"A", "B"})

	got := tracker.Eligible([]string{"A", "B"})
	want := []string{"A"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestSeedingRewardReset(t *testing.T) {
	tracker := NewSeedingRewardTracker()

	tracker.Observe([]string{"A"})
	tracker.Reset()

	got := tracker.Eligible([]string{"A"})

	if len(got) != 0 {
		t.Fatalf("expected no rewards after reset, got %v", got)
	}
}

func TestSeedingRewardRequiresObservation(t *testing.T) {
	tracker := NewSeedingRewardTracker()

	if got := tracker.Eligible([]string{"A"}); len(got) != 0 {
		t.Fatalf("expected no rewards without observation, got %v", got)
	}
}
