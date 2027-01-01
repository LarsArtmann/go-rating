package trueskill_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// rejectionCase is one exported method of the system that can return an error.
type rejectionCase struct {
	name string
	call func(system *trueskill.TrueSkill) error
}

// answerCase is one exported method of the system that cannot return an
// error, with what it answers on a system that nobody built.
type answerCase struct {
	name string
	call func(system *trueskill.TrueSkill) any
	want any
}

// rejections lists every exported method of the system that can return an
// error, each on a match of two newcomers.
func rejections() []rejectionCase {
	newcomer := trueskill.Default().Newcomer()
	skills := []trueskill.Skill{newcomer, newcomer}
	teams := [][]trueskill.Skill{{newcomer}, {newcomer}}

	return []rejectionCase{
		{"Rate", func(system *trueskill.TrueSkill) error {
			_, err := system.Rate(skills, rating.Match{})

			return err
		}},
		{"RateTeams", func(system *trueskill.TrueSkill) error {
			_, err := system.RateTeams(teams, rating.Match{})

			return err
		}},
		{"ExpectedScore", func(system *trueskill.TrueSkill) error {
			_, err := system.ExpectedScore(skills)

			return err
		}},
		{"PredictWin", func(system *trueskill.TrueSkill) error {
			_, err := system.PredictWin(teams)

			return err
		}},
	}
}

// answers lists every exported method of the system that cannot return an
// error with the answer it owes on a system that nobody built: Newcomer the
// zero skill, Quality, Expose and DrawProbability 0, and WinProbability the
// even chance, because the performance difference of equals is 0.
func answers() []answerCase {
	var zero trueskill.Skill

	newcomer := trueskill.Default().Newcomer()
	teams := [][]trueskill.Skill{{newcomer}, {newcomer}}

	return []answerCase{
		{"Newcomer", func(system *trueskill.TrueSkill) any { return system.Newcomer() }, zero},
		{"Quality", func(system *trueskill.TrueSkill) any { return system.Quality(teams) }, 0.0},
		{"Expose", func(system *trueskill.TrueSkill) any { return system.Expose(newcomer) }, 0.0},
		{"WinProbability", func(system *trueskill.TrueSkill) any {
			return system.WinProbability(newcomer, newcomer)
		}, 0.5},
		{"DrawProbability", func(system *trueskill.TrueSkill) any {
			return system.DrawProbability(newcomer, newcomer)
		}, 0.0},
	}
}

// TestZeroValue proves that every method of the system that can return an
// error rejects the zero value of the system with ErrInvalidOption and the
// message that tells the caller to build it with New or Default, and pins
// what the methods without an error answer on the zero value.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	assertRejections(t, new(trueskill.TrueSkill))
	assertAnswers(t, new(trueskill.TrueSkill))
}

// TestNilPointer proves that a nil pointer is treated as the zero value: every
// exported method answers what it answers on the zero value, the errors
// included, where every method used to panic with a nil pointer dereference.
func TestNilPointer(t *testing.T) {
	t.Parallel()

	assertRejections(t, nil)
	assertAnswers(t, nil)
}

// assertRejections calls every method that can return an error on system and
// requires an error that wraps ErrInvalidOption and ends with the sentence
// that tells the caller to build the system.
func assertRejections(t *testing.T, system *trueskill.TrueSkill) {
	t.Helper()

	const wantMessage = "the system is the zero value, build it with New or Default"

	for _, tc := range rejections() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(system)
			if !errors.Is(err, trueskill.ErrInvalidOption) {
				t.Fatalf("%s on a system nobody built gave error %v, want %v", tc.name, err, trueskill.ErrInvalidOption)
			}

			if !strings.HasSuffix(err.Error(), wantMessage) {
				t.Fatalf(
					"%s on a system nobody built gave error %q, want the suffix %q",
					tc.name,
					err.Error(),
					wantMessage,
				)
			}
		})
	}
}

// assertAnswers calls every method that cannot return an error on system and
// requires the answer the contract owes.
func assertAnswers(t *testing.T, system *trueskill.TrueSkill) {
	t.Helper()

	for _, tc := range answers() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.call(system); got != tc.want {
				t.Fatalf("%s on a system nobody built answered %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
