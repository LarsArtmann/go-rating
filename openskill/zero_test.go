package openskill_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
)

// zeroValueMessage is what every method that can return an error says to a
// system that no constructor built: the zero value and a nil pointer alike.
const zeroValueMessage = "the system is the zero value, build it with New or Default"

// rejectingCall is an exported method that can return an error, as a call on
// the system it is given.
type rejectingCall struct {
	name string
	call func(system *openskill.OpenSkill) error
}

// rejectingCalls lists the exported methods that can return an error, each
// called with the arguments a caller hands it.
func rejectingCalls() []rejectingCall {
	newcomer := openskill.Default().Newcomer()
	skills := []openskill.Skill{newcomer, newcomer}
	teams := [][]openskill.Skill{{newcomer}, {newcomer}}

	return []rejectingCall{
		{"Rate", func(system *openskill.OpenSkill) error {
			_, err := system.Rate(skills, rating.Match{})

			return err
		}},
		{"RateTeams", func(system *openskill.OpenSkill) error {
			_, err := system.RateTeams(teams, rating.Match{})

			return err
		}},
		{"PredictWin", func(system *openskill.OpenSkill) error {
			_, err := system.PredictWin(teams)

			return err
		}},
		{"PredictDraw", func(system *openskill.OpenSkill) error {
			_, err := system.PredictDraw(teams)

			return err
		}},
		{"ExpectedScore", func(system *openskill.OpenSkill) error {
			_, err := system.ExpectedScore(skills)

			return err
		}},
	}
}

// answeringCall is an exported method that answers a value and no error, as a
// call on the system it is given, next to the answer of the zero value.
type answeringCall struct {
	name      string
	call      func(system *openskill.OpenSkill) any
	zeroValue any
}

// answeringCalls lists the exported methods that answer a value and no error.
func answeringCalls() []answeringCall {
	newcomer := openskill.Default().Newcomer()

	return []answeringCall{
		{
			name:      "Newcomer",
			call:      func(system *openskill.OpenSkill) any { return system.Newcomer() },
			zeroValue: openskill.Skill{Mu: 0, Sigma: 0},
		},
		{
			name:      "Ordinal",
			call:      func(system *openskill.OpenSkill) any { return system.Ordinal(newcomer) },
			zeroValue: 0.0,
		},
		{
			name:      "WinProbability",
			call:      func(system *openskill.OpenSkill) any { return system.WinProbability(newcomer, newcomer) },
			zeroValue: 0.0,
		},
		{
			name:      "DrawProbability",
			call:      func(system *openskill.OpenSkill) any { return system.DrawProbability(newcomer, newcomer) },
			zeroValue: 0.0,
		},
	}
}

// TestZeroValue proves that every method of the system treats the zero value
// as unbuilt: each method that can return an error rejects it with
// ErrInvalidOption and the message that tells the caller to build it with New
// or Default, and each other method answers the zero skill or zero.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	zero := new(openskill.OpenSkill)

	for _, tc := range rejectingCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			requireZeroValueRejection(t, tc.name, tc.call(zero))
		})
	}

	for _, tc := range answeringCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.call(zero); got != tc.zeroValue {
				t.Errorf("%s on the zero value gave %v, want %v", tc.name, got, tc.zeroValue)
			}
		})
	}
}

// TestNilPointer proves that a nil pointer is treated exactly like the zero
// value by every exported method: each method that can return an error
// rejects it with ErrInvalidOption and the message of the zero value, and
// each other method answers what the zero value answers, Newcomer the zero
// skill.
func TestNilPointer(t *testing.T) {
	t.Parallel()

	nilPointer, zero := (*openskill.OpenSkill)(nil), new(openskill.OpenSkill)

	for _, tc := range rejectingCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			requireZeroValueRejection(t, tc.name, tc.call(nilPointer))
		})
	}

	for _, tc := range answeringCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got, want := tc.call(nilPointer), tc.call(zero); got != want {
				t.Errorf("%s on a nil pointer gave %v, want %v, the answer of the zero value", tc.name, got, want)
			}
		})
	}
}

// requireZeroValueRejection fails the test unless err matches ErrInvalidOption
// and ends with the message of the zero value.
func requireZeroValueRejection(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, openskill.ErrInvalidOption) {
		t.Fatalf("%s gave error %v, want one that matches %v", name, err, openskill.ErrInvalidOption)
	}

	if !strings.HasSuffix(err.Error(), zeroValueMessage) {
		t.Fatalf("%s gave error %q, want the suffix %q", name, err.Error(), zeroValueMessage)
	}
}
