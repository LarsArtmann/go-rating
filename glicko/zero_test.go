package glicko_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/glicko"
	"github.com/larsartmann/go-rating/rating"
)

// TestZeroValue proves that every method of the system that can return an
// error rejects the zero value of the system with ErrInvalidOption and the
// message that tells the caller to build it with New or Default.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	const wantMessage = "the system is the zero value, build it with New or Default"

	newcomer := glicko.Default().Newcomer()
	skills := []glicko.Skill{newcomer, newcomer}

	for _, tc := range []struct {
		name string
		call func(system *glicko.Glicko) error
	}{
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(new(glicko.Glicko))
			if !errors.Is(err, glicko.ErrInvalidOption) {
				t.Fatalf("%s on the zero value gave error %v, want %v", tc.name, err, glicko.ErrInvalidOption)
			}

			if !strings.HasSuffix(err.Error(), wantMessage) {
				t.Fatalf("%s on the zero value gave error %q, want the suffix %q", tc.name, err.Error(), wantMessage)
			}
		})
	}
}
