// This file pins that skills a user can really hold never reach ErrOverflow in the five models.

package openskill_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
)

// everyModel lists the five Weng-Lin models.
var everyModel = []openskill.Model{
	openskill.PlackettLuce,
	openskill.BradleyTerryFull,
	openskill.BradleyTerryPartial,
	openskill.ThurstoneMostellerFull,
	openskill.ThurstoneMostellerPartial,
}

// realisticExtremes are the two-sides matches whose skills a user can really
// hold at the far end of that range: two newcomers, a mean gap of 1000, and a
// sigma shrunk to 0.1 against the reference sigma. No posterior is pinned:
// the contract is that every model rates them without an error.
var realisticExtremes = []struct {
	name   string
	skills []openskill.Skill
}{
	{"two newcomers", []openskill.Skill{{Mu: 25, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}}},
	{"mean gap of 1000", []openskill.Skill{{Mu: 1025, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}}},
	{"sigma shrunk to 0.1", []openskill.Skill{{Mu: 25, Sigma: 0.1}, {Mu: 25, Sigma: 25.0 / 3}}},
}

// TestRate_RealisticExtremesDoNotOverflow checks that every model rates the
// realistic extremes without an error and to finite posteriors, so that
// ErrOverflow stays out of reach for a skill a user can really hold.
func TestRate_RealisticExtremesDoNotOverflow(t *testing.T) {
	t.Parallel()

	for _, model := range everyModel {
		t.Run(model.String(), func(t *testing.T) {
			t.Parallel()

			system, err := openskill.New(model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			for _, tc := range realisticExtremes {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()

					requireFinitePosteriors(t, system, tc.skills)
				})
			}
		})
	}
}

// requireFinitePosteriors fails the test when Rate returns an error or a
// posterior whose mean is not finite or whose sigma is not finite and positive.
func requireFinitePosteriors(t *testing.T, system *openskill.OpenSkill, skills []openskill.Skill) {
	t.Helper()

	rated, err := system.Rate(skills, rating.Match{})
	if err != nil {
		t.Fatalf("Rate(%v): got error %v, want none", skills, err)
	}

	if len(rated) != len(skills) {
		t.Fatalf("Rate(%v): got %d skills, want %d", skills, len(rated), len(skills))
	}

	for i, s := range rated {
		if math.IsNaN(s.Mu) || math.IsInf(s.Mu, 0) || math.IsNaN(s.Sigma) || math.IsInf(s.Sigma, 0) || s.Sigma <= 0 {
			t.Errorf("skill %d: got %v, want a finite mean and a finite positive sigma", i, s)
		}
	}
}
