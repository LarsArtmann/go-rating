package glicko2_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/rating"
)

// zeroCase is one method call of Glicko2 that can return an error.
type zeroCase struct {
	name string
	call func(system *glicko2.Glicko2) error
}

// TestZeroValue proves that every method that can return an error rejects the
// zero value of the system with ErrInvalidOption and a message naming the fix.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	for _, tc := range zeroCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(new(glicko2.Glicko2))
			if !errors.Is(err, glicko2.ErrInvalidOption) {
				t.Fatalf("%s on the zero value returned error %v, want ErrInvalidOption", tc.name, err)
			}

			want := "the system is the zero value, build it with New or Default"
			if !strings.HasSuffix(err.Error(), want) {
				t.Fatalf("%s on the zero value returned error %q, want it to end with %q", tc.name, err.Error(), want)
			}
		})
	}
}

// zeroCases lists every method that can return an error, called with a
// newcomer of Default.
func zeroCases() []zeroCase {
	newcomer := glicko2.Default().Newcomer()

	return []zeroCase{
		{
			"Duel",
			func(system *glicko2.Glicko2) error {
				_, _, err := system.Duel(newcomer, newcomer, rating.Win)

				return err
			},
		},
		{
			"Rate",
			func(system *glicko2.Glicko2) error {
				_, err := system.Rate([]glicko2.Skill{newcomer, newcomer}, rating.Match{})

				return err
			},
		},
		{
			"ExpectedScore",
			func(system *glicko2.Glicko2) error {
				_, err := system.ExpectedScore([]glicko2.Skill{newcomer, newcomer})

				return err
			},
		},
		{
			"RatePeriod",
			func(system *glicko2.Glicko2) error {
				_, err := system.RatePeriod(newcomer, glicko2.Game{Opponent: newcomer, Outcome: rating.Win})

				return err
			},
		},
		{
			"Idle",
			func(system *glicko2.Glicko2) error {
				_, err := system.Idle(newcomer, 1)

				return err
			},
		},
	}
}
