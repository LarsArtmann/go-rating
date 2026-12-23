package glicko_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/glicko"
	"github.com/larsartmann/go-rating/rating"
)

// zeroValueMessage is what every method that can return an error says to a
// system that no constructor built: the zero value and a nil pointer alike.
const zeroValueMessage = "the system is the zero value, build it with New or Default"

// rejectingCall is an exported method that can return an error, as a call on
// the system it is given.
type rejectingCall struct {
	name string
	call func(system *glicko.Glicko) error
}

// answeringCall is an exported method that answers a value and no error, as a
// call on the system it is given, next to the answer it owes a system that no
// constructor built.
type answeringCall struct {
	name    string
	call    func(system *glicko.Glicko) any
	unbuilt any
}

// rejectingCalls lists the exported methods that can return an error, each on
// a match or a period of two newcomers.
func rejectingCalls() []rejectingCall {
	newcomer := glicko.Default().Newcomer()
	skills := []glicko.Skill{newcomer, newcomer}

	return []rejectingCall{
		{"Duel", func(system *glicko.Glicko) error {
			_, _, err := system.Duel(newcomer, newcomer, rating.Win)

			return err
		}},
		{"Rate", func(system *glicko.Glicko) error {
			_, err := system.Rate(skills, rating.Match{})

			return err
		}},
		{"ExpectedScore", func(system *glicko.Glicko) error {
			_, err := system.ExpectedScore(skills)

			return err
		}},
		{"RatePeriod", func(system *glicko.Glicko) error {
			_, err := system.RatePeriod(newcomer, glicko.Game{Opponent: newcomer, Outcome: rating.Win})

			return err
		}},
		{"Idle", func(system *glicko.Glicko) error {
			_, err := system.Idle(newcomer, 1)

			return err
		}},
	}
}

// answeringCalls lists the exported methods that answer a value and no error:
// Newcomer, which owes the zero skill to a system that no constructor built.
func answeringCalls() []answeringCall {
	return []answeringCall{
		{
			name:    "Newcomer",
			call:    func(system *glicko.Glicko) any { return system.Newcomer() },
			unbuilt: glicko.Skill{},
		},
	}
}

// TestZeroValue proves that every exported method treats the zero value as a
// system nobody built: each method that can return an error rejects it with
// ErrInvalidOption and the message that tells the caller to build it with New
// or Default, and Newcomer answers the zero skill.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	assertUnbuilt(t, new(glicko.Glicko), "the zero value")
}

// TestNilPointer proves that a nil pointer is treated exactly like the zero
// value by every exported method: each method that can return an error
// rejects it with ErrInvalidOption and the message of the zero value, and
// Newcomer answers the zero skill, where every method used to panic with a nil
// pointer dereference.
func TestNilPointer(t *testing.T) {
	t.Parallel()

	assertUnbuilt(t, nil, "a nil pointer")
}

// assertUnbuilt calls every exported method on system, which no constructor
// built, and requires what such a system is owed: a rejection by each method
// that can return an error and the answer of the table by each other one.
func assertUnbuilt(t *testing.T, system *glicko.Glicko, what string) {
	t.Helper()

	for _, tc := range rejectingCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			requireZeroValueRejection(t, tc.name+" on "+what, tc.call(system))
		})
	}

	for _, tc := range answeringCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.call(system); got != tc.unbuilt {
				t.Errorf("%s on %s gave %v, want %v", tc.name, what, got, tc.unbuilt)
			}
		})
	}
}

// requireZeroValueRejection fails the test unless err matches ErrInvalidOption
// and ends with the message of the zero value.
func requireZeroValueRejection(t *testing.T, call string, err error) {
	t.Helper()

	if !errors.Is(err, glicko.ErrInvalidOption) {
		t.Fatalf("%s gave error %v, want one that matches %v", call, err, glicko.ErrInvalidOption)
	}

	if !strings.HasSuffix(err.Error(), zeroValueMessage) {
		t.Fatalf("%s gave error %q, want the suffix %q", call, err.Error(), zeroValueMessage)
	}
}
