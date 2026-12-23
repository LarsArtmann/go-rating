// This file pins the bound of ErrOverflow: skills a user can really hold never reach it in the five models, and neither does a mean alone, however far from the others, since the Plackett-Luce model reduces each of its sums by its largest quotient; it starts where the square of a sigma leaves the float64 range.

package openskill_test

import (
	"errors"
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

// sidesCase is one match of two one-member teams: a name and the skills of
// its sides, in finishing order.
type sidesCase struct {
	name   string
	skills []openskill.Skill
}

// realisticExtremes are the two-sides matches whose skills a user can really
// hold at the far end of that range: two newcomers, a mean gap of 1000, and a
// sigma shrunk to 0.1 against the reference sigma. No posterior is pinned:
// the contract is that every model rates them without an error.
var realisticExtremes = []sidesCase{
	{"two newcomers", []openskill.Skill{{Mu: 25, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}}},
	{"mean gap of 1000", []openskill.Skill{{Mu: 1025, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}}},
	{"sigma shrunk to 0.1", []openskill.Skill{{Mu: 25, Sigma: 0.1}, {Mu: 25, Sigma: 25.0 / 3}}},
}

// hugeMeans are the two-sides matches whose mean left the realistic range far
// behind, against a newcomer at the reference sigma: the input of an
// independent review, a mean of 1e4 at a sigma of 8.33; a mean of 1e300; a
// mean of minus 1e300 that wins; and a mean of minus 1e4 that finishes last.
// Before the Plackett-Luce model reduced its sums, the first case overflowed,
// where exp(mu / c) left the float64 range from a mean of about 9350 on, and
// the last returned NaN, where the exponential of a team that finished last
// vanished from a mean of about minus 9800 on. No posterior is pinned: the
// contract is that every model rates them without an error.
var hugeMeans = []sidesCase{
	{
		name:   "review input: a mean of 1e4 at a sigma of 8.33",
		skills: []openskill.Skill{{Mu: 1e4, Sigma: 8.33}, {Mu: 25, Sigma: 25.0 / 3}},
	},
	{
		name:   "a mean of 1e300",
		skills: []openskill.Skill{{Mu: 1e300, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	},
	{
		name:   "a mean of minus 1e300 that wins",
		skills: []openskill.Skill{{Mu: -1e300, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	},
	{
		name:   "a mean of minus 1e4 that finishes last",
		skills: []openskill.Skill{{Mu: 25, Sigma: 25.0 / 3}, {Mu: -1e4, Sigma: 25.0 / 3}},
	},
}

// sigmaLimit is the largest sigma whose square is still a float64: the square
// root of the largest finite float64.
const sigmaLimit = 1.3407807929942596e154

// TestRate_RealisticExtremesDoNotOverflow checks that every model rates the
// realistic extremes without an error and to finite posteriors, so that
// ErrOverflow stays out of reach for a skill a user can really hold.
func TestRate_RealisticExtremesDoNotOverflow(t *testing.T) {
	t.Parallel()

	requireEveryModelRates(t, realisticExtremes)
}

// TestRate_HugeMeansDoNotOverflow checks that no model reaches ErrOverflow on
// a mean alone, as far as 1e300 from the others, the Plackett-Luce model
// included.
func TestRate_HugeMeansDoNotOverflow(t *testing.T) {
	t.Parallel()

	requireEveryModelRates(t, hugeMeans)
}

// TestRate_OverflowStartsWhereTheSigmaSquareOverflows pins, for every model,
// where ErrOverflow starts: a sigma whose square is still a float64 rates
// without an error, and a sigma above it returns an error wrapping
// ErrOverflow.
func TestRate_OverflowStartsWhereTheSigmaSquareOverflows(t *testing.T) {
	t.Parallel()

	newcomer := openskill.Default().Newcomer()

	for _, model := range everyModel {
		t.Run(model.String(), func(t *testing.T) {
			t.Parallel()

			system, err := openskill.New(model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			requireFinitePosteriors(t, system, []openskill.Skill{{Mu: 25, Sigma: sigmaLimit}, newcomer})

			_, err = system.Rate([]openskill.Skill{{Mu: 25, Sigma: 1.35e154}, newcomer}, rating.Match{})
			if !errors.Is(err, openskill.ErrOverflow) {
				t.Errorf("Rate with a sigma of 1.35e154 gave %v, want an error that matches %v",
					err, openskill.ErrOverflow)
			}
		})
	}
}

// requireEveryModelRates checks, for every model, that Rate rates each case of
// two sides without an error and to finite posteriors.
func requireEveryModelRates(t *testing.T, cases []sidesCase) {
	t.Helper()

	for _, model := range everyModel {
		t.Run(model.String(), func(t *testing.T) {
			t.Parallel()

			system, err := openskill.New(model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			for _, tc := range cases {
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
