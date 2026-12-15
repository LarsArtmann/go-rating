package trueskill_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// TestZeroValue proves that every method of the system that can return an
// error rejects the zero value of the system with ErrInvalidOption and the
// message that tells the caller to build it with New or Default.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	const wantMessage = "the system is the zero value, build it with New or Default"

	newcomer := trueskill.Default().Newcomer()
	skills := []trueskill.Skill{newcomer, newcomer}
	teams := [][]trueskill.Skill{{skills[0]}, {skills[1]}}

	for _, tc := range []struct {
		name string
		call func(system *trueskill.TrueSkill) error
	}{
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(new(trueskill.TrueSkill))
			if !errors.Is(err, trueskill.ErrInvalidOption) {
				t.Fatalf("%s on the zero value gave error %v, want %v", tc.name, err, trueskill.ErrInvalidOption)
			}

			if !strings.HasSuffix(err.Error(), wantMessage) {
				t.Fatalf("%s on the zero value gave error %q, want the suffix %q", tc.name, err.Error(), wantMessage)
			}
		})
	}
}
