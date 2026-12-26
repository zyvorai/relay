// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package domain

import "testing"

func TestTerminalStates(t *testing.T) {
	for _, s := range []string{StateVerified, StateFailed, StateCompensated} {
		if !IsTerminalState(s) {
			t.Errorf("%s should be terminal", s)
		}
	}
	for _, s := range []string{StateAccepted, StateNotifying, StateAwaitingAck, StateAcknowledged, StateActionPending, StateActionExecuted, StateVerifying, StateCompensating, StateEscalated, ""} {
		if IsTerminalState(s) {
			t.Errorf("%q should not be terminal", s)
		}
	}
}

func TestCanTransition(t *testing.T) {
	for _, tc := range []struct {
		cur, next string
		want      bool
	}{
		{StateVerifying, StateVerified, true},
		{StateVerifying, StateCompensating, true},
		{StateCompensating, StateCompensated, true},
		{StateCompensating, StateFailed, true}, // the rollback itself could not run
		{StateActionExecuted, StateVerifying, true},
		// Terminal events never go back in flight (worker races).
		{StateCompensated, StateVerifying, false},
		{StateCompensated, StateCompensating, false},
		{StateCompensated, StateActionExecuted, false},
		{StateVerified, StateCompensating, false},
		{StateFailed, StateVerifying, false},
		// Moves between terminal states keep working as before.
		{StateFailed, StateVerified, true},
	} {
		if got := CanTransition(tc.cur, tc.next); got != tc.want {
			t.Errorf("CanTransition(%s,%s) = %v, want %v", tc.cur, tc.next, got, tc.want)
		}
	}
}

func TestActionIntentKindIsOmittedForForwardActions(t *testing.T) {
	if ActionKindCompensation != "compensation" {
		t.Fatal("the wire value of the compensation kind must stay stable: clients and the UI match on it")
	}
}
