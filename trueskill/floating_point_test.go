// This file pins the inputs that every check accepts and whose rating ends in ErrFloatingPoint: the arithmetic of the truncated Gaussian gives up on them, as the reference implementation does.

package trueskill

import (
	"errors"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// floatingCase is a match that every check accepts and whose rating ends in an
// error wrapping ErrFloatingPoint.
type floatingCase struct {
	name    string
	options []Option
	// teams is nil for a match of two newcomers of the system.
	teams [][]Skill
	match rating.Match
}

// floatingCases lists the inputs the doc comment of ErrFloatingPoint names,
// with the two whose match cannot be standardized.
func floatingCases() []floatingCase {
	newcomer := Skill{Mu: 25, Sigma: 25.0 / 3}
	tie := rating.Match{Ranks: []int{0, 0}}
	zeroWeights := rating.Match{Weights: [][]float64{{0}, {0}}}

	return []floatingCase{
		{"decided, 575 points apart", nil, [][]Skill{{newcomer}, {{600, 25.0 / 3}}}, rating.Match{}},
		{"tie, 520 points apart", nil, [][]Skill{{newcomer}, {{545, 25.0 / 3}}}, tie},
		{"sigma whose square overflows", []Option{Sigma(1.3e154)}, nil, rating.Match{}},
		{"both weights 0, decided", nil, [][]Skill{{newcomer}, {newcomer}}, zeroWeights},
		{"tie without draws", []Option{DrawProbability(0)}, nil, tie},
		{"draw probability that rounds to 1", []Option{DrawProbability(0.9999999999999999)}, nil, rating.Match{}},
		{"means whose difference overflows", nil, [][]Skill{{{1e308, 25.0 / 3}}, {{-1e308, 25.0 / 3}}}, rating.Match{}},
	}
}

// TestErrFloatingPoint reaches every input that ends in an error wrapping
// ErrFloatingPoint and requires that error and no skills.
func TestErrFloatingPoint(t *testing.T) {
	t.Parallel()

	for _, tc := range floatingCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.options...)
			if err != nil {
				t.Fatalf("New returned an error: %v", err)
			}

			teams := tc.teams
			if teams == nil {
				newcomer := system.Newcomer()
				teams = [][]Skill{{newcomer}, {newcomer}}
			}

			got, err := system.RateTeams(teams, tc.match)
			if !errors.Is(err, ErrFloatingPoint) {
				t.Fatalf("RateTeams returned %v and %v, want an error wrapping ErrFloatingPoint", got, err)
			}

			if got != nil {
				t.Errorf("RateTeams returned %v with the error, want no skills", got)
			}
		})
	}
}
