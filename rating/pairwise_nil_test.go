package rating_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// TestPairwiseNilDuelRate checks that Rate of a pairwise system built without
// a duel answers with ErrNilDuel and a nil slice instead of a panic, whether
// the duel is a nil interface or a typed nil pointer, and before the match is
// checked.
func TestPairwiseNilDuelRate(t *testing.T) {
	t.Parallel()

	newcomer := elo.Default().Newcomer()

	tests := []struct {
		name   string
		duel   rating.Duel[elo.Skill]
		skills []elo.Skill
	}{
		{"nil duel", nil, []elo.Skill{newcomer, newcomer}},
		{"nil duel before the match is checked", nil, nil},
		{"nil pointer duel", (*elo.Elo)(nil), []elo.Skill{newcomer, newcomer}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := rating.Pairwise(tc.duel).Rate(tc.skills, rating.Match{})
			if !errors.Is(err, rating.ErrNilDuel) {
				t.Errorf("Rate error = %v, want one that matches %v", err, rating.ErrNilDuel)
			}

			if got != nil {
				t.Errorf("Rate = %v, want a nil slice on error", got)
			}
		})
	}
}

// TestPairwiseNilDuelNewcomer checks that Newcomer of a pairwise system built
// without a duel is the zero skill instead of a panic.
func TestPairwiseNilDuelNewcomer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		duel rating.Duel[elo.Skill]
	}{
		{"nil duel", nil},
		{"nil pointer duel", (*elo.Elo)(nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := rating.Pairwise(tc.duel).Newcomer(); got != (elo.Skill{}) {
				t.Errorf("Newcomer = %v, want the zero skill", got)
			}
		})
	}
}

// TestPairwiseBuiltDuel checks that a duel a constructor built still rates
// through Pairwise as before: with the classic settings of the Elo system two
// equal newcomers end sixteen points apart after a win and unchanged after a
// draw.
func TestPairwiseBuiltDuel(t *testing.T) {
	t.Parallel()

	system := elo.Default()

	tests := []struct {
		name  string
		match rating.Match
		want  []elo.Skill
	}{
		{"zero match", rating.Match{}, []elo.Skill{{Rating: 1516}, {Rating: 1484}}},
		{"tie", rating.Tie(2), []elo.Skill{{Rating: 1500}, {Rating: 1500}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			skills := []elo.Skill{system.Newcomer(), system.Newcomer()}

			got, err := rating.Pairwise(system).Rate(skills, tc.match)
			if err != nil {
				t.Fatalf("Rate returned error: %v", err)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("Rate = %v, want %v", got, tc.want)
			}
		})
	}
}
