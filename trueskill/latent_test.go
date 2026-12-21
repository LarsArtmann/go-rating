// This file pins the latent shapes of a match that the quality helpers and
// the draw margin never see: comparisonMatrix and checkTeams reject the
// shapes first, so the divisions by the member count and the margin of a
// match without sides stay out of reach.

package trueskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// latentShape pairs a match shape that comparisonMatrix and checkTeams
// reject with its name.
type latentShape struct {
	name  string
	teams [][]Skill
}

// latentShapes returns the shapes a triage noted: no teams at all, nil teams
// and teams without members, with and without a newcomer on the other side.
func latentShapes() []latentShape {
	return []latentShape{
		{"nil", nil},
		{"one nil team", [][]Skill{nil}},
		{"two nil teams", [][]Skill{nil, nil}},
		{"two empty teams", [][]Skill{{}, {}}},
		{"one empty side", [][]Skill{{}, {Default().Newcomer()}}},
	}
}

// TestLatentShapes proves that the shapes comparisonMatrix rejects give a
// quality of exactly 0 and the shapes checkTeams rejects give RateTeams an
// error, both without reaching a division by zero or a margin without sides.
func TestLatentShapes(t *testing.T) {
	t.Parallel()

	for _, tc := range latentShapes() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := Default().Quality(tc.teams); got != 0 {
				t.Errorf("Quality of %v returned %v, want exactly 0", tc.teams, got)
			}

			_, err := Default().RateTeams(tc.teams, rating.Match{})
			if err == nil {
				t.Fatalf("RateTeams of %v returned no error, want an error", tc.teams)
			}
		})
	}
}
