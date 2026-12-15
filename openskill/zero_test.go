package openskill_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
)

// TestZeroValue proves that every method of the system that can return an
// error rejects the zero value of the system with ErrInvalidOption and the
// message that tells the caller to build it with New or Default.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	const wantMessage = "the system is the zero value, build it with New or Default"

	newcomer := openskill.Default().Newcomer()
	skills := []openskill.Skill{newcomer, newcomer}
	teams := [][]openskill.Skill{{newcomer}, {newcomer}}

	for _, tc := range []struct {
		name string
		call func(system *openskill.OpenSkill) error
	}{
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(new(openskill.OpenSkill))
			if !errors.Is(err, openskill.ErrInvalidOption) {
				t.Fatalf("%s on the zero value gave error %v, want %v", tc.name, err, openskill.ErrInvalidOption)
			}

			if !strings.HasSuffix(err.Error(), wantMessage) {
				t.Fatalf("%s on the zero value gave error %q, want the suffix %q", tc.name, err.Error(), wantMessage)
			}
		})
	}
}
