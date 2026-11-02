package main

import (
	"reflect"
	"testing"
)

func TestRewardTransientCountMismatchDoesNotDiscardExistingCandidates(t *testing.T) {
	tr := NewSeedingRewardTracker()
	if !tr.ObserveConsistent([]string{"A", "B"}, 2) {
		t.Fatal("start snapshot rejected")
	}
	if tr.ObserveConsistent([]string{"A"}, 2) {
		t.Fatal("mismatch accepted")
	}
	if !tr.ObserveConsistent([]string{"A", "B", "C"}, 3) {
		t.Fatal("recovery rejected")
	}
	if got, want := tr.Eligible([]string{"A", "B", "C"}), []string{"A", "B", "C"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRewardConfirmedDepartureStillDisqualifies(t *testing.T) {
	tr := NewSeedingRewardTracker()
	tr.ObserveConsistent([]string{"A", "B"}, 2)
	tr.ObserveConsistent([]string{"A"}, 1)
	tr.ObserveConsistent([]string{"A", "B"}, 2)
	if got, want := tr.Eligible([]string{"A", "B"}), []string{"A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRewardInvalidSamplesDoNotChangeState(t *testing.T) {
	tr := NewSeedingRewardTracker()
	tr.ObserveConsistent([]string{"A"}, 1)
	for _, sample := range [][]string{{"A", "A"}, {"A", ""}} {
		if tr.ObserveConsistent(sample, 2) {
			t.Fatalf("invalid accepted: %q", sample)
		}
	}
	if got := tr.Eligible([]string{"A"}); len(got) != 1 || got[0] != "A" {
		t.Fatalf("candidate lost: %v", got)
	}
}
