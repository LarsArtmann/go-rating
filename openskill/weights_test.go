// This file pins how the five models read the weights of a match: relative to each other within a team, rescaled onto the range 1 to 2, with nil counting every member as 1.

package openskill

import (
	"math"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// weightScenarios lists, for every model, the golden scenario with weights:
// the weights the pinned reference run rated and the posterior skills it
// returned.
func weightScenarios() []refCase {
	scenarios := make([]refCase, 0, len(plackettLuceRateCases)+len(pairwiseRateCases))

	for _, tc := range slices.Concat(plackettLuceRateCases, pairwiseRateCases) {
		if tc.weights != nil {
			scenarios = append(scenarios, tc)
		}
	}

	return scenarios
}

// TestRateTeams_WeightsAreRelative pins, for every model, what the weights of
// a match do. The weights of a team are relative to each other and are
// rescaled onto the range 1 to 2: a team of one member always counts 2 and a
// team whose weights are all equal counts 1 for every member, whatever their
// values, which is also what nil weights count. No posterior is read from the
// code under test: the checks pin that results are equal, that nil differs
// by exactly the factor between 1 and 2, and that an affine change of the
// reference weights keeps the reference result.
func TestRateTeams_WeightsAreRelative(t *testing.T) {
	t.Parallel()

	for _, tc := range weightScenarios() {
		t.Run(tc.model.String(), func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model, Mu(tc.mu), Sigma(tc.sigma))
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			t.Run("equal weights of one-member teams agree", func(t *testing.T) {
				t.Parallel()

				checkEqualWeightsAgree(t, system)
			})
			t.Run("nil counts one and a lone member counts two", func(t *testing.T) {
				t.Parallel()

				checkNilCountsOne(t, system)
			})
			t.Run("the scale of equal weights does not matter", func(t *testing.T) {
				t.Parallel()

				checkScaleDoesNotMatter(t, system)
			})
			t.Run("an affine change of the reference weights keeps the reference result", func(t *testing.T) {
				t.Parallel()

				checkAffineWeights(t, system, tc)
			})
		})
	}
}

// checkEqualWeightsAgree fails the test unless the one-member teams give one
// and the same result for the weights 1, 0, 0.5 and 1000.
func checkEqualWeightsAgree(t *testing.T, system *OpenSkill) {
	t.Helper()

	one := rateNewcomers(t, system, []int{1, 1}, [][]float64{{1}, {1}})

	for _, pattern := range []float64{0, 0.5, 1000} {
		got := rateNewcomers(t, system, []int{1, 1}, [][]float64{{pattern}, {pattern}})
		if !slices.Equal(got, one) {
			t.Errorf("weights of %v gave %v, want the result of weights of 1, %v", pattern, got, one)
		}
	}
}

// checkNilCountsOne fails the test unless nil weights differ from the weights
// of a lone member by exactly the factor between 1 and 2: a member's mean
// moves by the mean shift of its team times its weight when the shift is not
// negative and by the shift over the weight otherwise, so the winner gains
// twice as much with the weight 2 as with the 1 of nil, and the loser loses
// half as much.
func checkNilCountsOne(t *testing.T, system *OpenSkill) {
	t.Helper()

	withNil := rateNewcomers(t, system, []int{1, 1}, nil)
	withWeights := rateNewcomers(t, system, []int{1, 1}, [][]float64{{1}, {1}})

	if slices.Equal(withNil, withWeights) {
		t.Fatalf("nil weights and weights of 1 gave the same result %v, want nil to differ", withNil)
	}

	prior := system.mu
	gainNil, gainWeighted := withNil[0].Mu-prior, withWeights[0].Mu-prior
	lossNil, lossWeighted := prior-withNil[1].Mu, prior-withWeights[1].Mu

	if math.Abs(gainWeighted-2*gainNil) > rateTolerance || math.Abs(lossWeighted-lossNil/2) > rateTolerance {
		t.Errorf("nil gave a gain of %v and a loss of %v, weights of 1 gave %v and %v, "+
			"want twice the gain and half the loss", gainNil, lossNil, gainWeighted, lossWeighted)
	}
}

// checkScaleDoesNotMatter fails the test unless two-member teams whose weights
// are all equal give, at any scale, exactly the result of nil weights.
func checkScaleDoesNotMatter(t *testing.T, system *OpenSkill) {
	t.Helper()

	withNil := rateNewcomers(t, system, []int{2, 2}, nil)

	for _, scale := range []float64{0, 0.5, 1, 1000} {
		got := rateNewcomers(t, system, []int{2, 2}, [][]float64{{scale, scale}, {scale, scale}})
		if !slices.Equal(got, withNil) {
			t.Errorf("equal weights of %v gave %v, want the result of nil weights, %v", scale, got, withNil)
		}
	}
}

// checkAffineWeights fails the test unless the golden scenario, rated with
// its reference weights multiplied by 3 and shifted by 7, still gives the
// posterior skills of the pinned reference run.
func checkAffineWeights(t *testing.T, system *OpenSkill, tc refCase) {
	t.Helper()

	teams := newcomers(tc.mu, tc.sigma, tc.sizes)

	got, err := system.RateTeams(teams, rating.Match{Ranks: tc.ranks, Weights: affineWeights(tc.weights, 3, 7)})
	if err != nil {
		t.Fatalf("RateTeams: %v", err)
	}

	within(t, flatten(got), tc.expected, rateTolerance)
}

// rateNewcomers rates teams of newcomers of the sizes, in finishing order,
// with the weights, and returns the flattened posterior; it fails the test on
// an error.
func rateNewcomers(t *testing.T, system *OpenSkill, sizes []int, weights [][]float64) []Skill {
	t.Helper()

	got, err := system.RateTeams(newcomers(system.mu, system.sigma, sizes), rating.Match{Weights: weights})
	if err != nil {
		t.Fatalf("RateTeams with weights %v: %v", weights, err)
	}

	return flatten(got)
}

// affineWeights returns the weights of every team multiplied by factor and
// shifted by offset, a change that leaves their order and their distances in
// proportion, so that the weights rescaled onto the range 1 to 2 are the same.
func affineWeights(weights [][]float64, factor, offset float64) [][]float64 {
	changed := make([][]float64, len(weights))
	for i, team := range weights {
		changed[i] = make([]float64, len(team))
		for j, weight := range team {
			changed[i][j] = factor*weight + offset
		}
	}

	return changed
}

// handDerivedTolerance is the tolerance of the note's example: the note derives
// every number by hand and rounds it to four decimals, so the test allows one
// unit in that last printed place, not the rateTolerance of the pinned rows.
const handDerivedTolerance = 1e-4

// TestRateTeams_WeightsNoteExample pins the hand-derived example of the weights
// note, docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md,
// section "What the reference does": the Bradley-Terry full pair model rates two
// two-member teams of newcomers, mu 25, sigma 25/3, beta 25/6, tau 0, the first
// team wins, and both teams carry the weights {1, 0.5}, which the relative
// reading rescales to {2, 1}. Every mu and sigma in the table is the note's hand
// derivation, rounded to four decimals; the executed reference run of the same
// scenario agrees with every cell within that rounding.
func TestRateTeams_WeightsNoteExample(t *testing.T) {
	t.Parallel()

	system, err := New(BradleyTerryFull, Mu(25), Sigma(25.0/3.0), Beta(25.0/6.0), Tau(0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	match := rating.Match{Ranks: []int{0, 1}, Weights: [][]float64{{1, 0.5}, {1, 0.5}}}

	rated, err := system.RateTeams(newcomers(25, 25.0/3.0, []int{2, 2}), match)
	if err != nil {
		t.Fatalf("RateTeams: %v", err)
	}

	posteriors := flatten(rated)

	for _, tc := range []struct {
		name   string
		member int
		mu     float64
		sigma  float64
	}{
		{name: "a, winner, full", member: 0, mu: 28.9284, sigma: 8.0187},
		{name: "b, winner, half", member: 1, mu: 26.9642, sigma: 8.1776},
		{name: "c, loser, full", member: 2, mu: 24.0179, sigma: 8.2558},
		{name: "d, loser, half", member: 3, mu: 23.0358, sigma: 8.1776},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := posteriors[tc.member]
			if math.Abs(got.Mu-tc.mu) > handDerivedTolerance || math.Abs(got.Sigma-tc.sigma) > handDerivedTolerance {
				t.Errorf("member %d: got (%v, %v), want (%v, %v)", tc.member, got.Mu, got.Sigma, tc.mu, tc.sigma)
			}
		})
	}
}

// weightCornerCases holds the two normalization corners of the golden weights
// scenario, a team whose weights are all equal and a team of one member, with
// the posterior skills the pinned reference returned: the two scenarios were
// rated through PlackettLuce of openskill.py at commit
// 65a675d21d9a0d5405731385e83be9aa781537ec by the run that
// python3 /home/lars/.cache/go-rating/refs/run_t188.py prints, at the mu and
// sigma the golden PlackettLuce rows pin, and every digit below is that run's
// output at 17 significant digits.
var weightCornerCases = []refCase{
	{
		model: PlackettLuce, scenario: "all-equal weights", mu: 20.35125162611535, sigma: 8.33148112355601,
		sizes:   []int{2, 2},
		ranks:   []int{0, 1},
		weights: [][]float64{{0.5, 0.5}, {0.3, 0.7}},
		expected: []Skill{
			{Mu: 22.315061192386459, Sigma: 8.176156760223332},
			{Mu: 22.315061192386459, Sigma: 8.176156760223332},
			{Mu: 18.38744205984424, Sigma: 8.176156760223332},
			{Mu: 19.369346842979795, Sigma: 8.2543946332956555},
		},
	},
	{
		model: PlackettLuce, scenario: "one member against two", mu: 20.35125162611535, sigma: 8.33148112355601,
		sizes:   []int{1, 2},
		ranks:   []int{0, 1},
		weights: [][]float64{{1}, {1, 0.5}},
		expected: []Skill{
			{Mu: 27.358994539270409, Sigma: 8.1156380180961936},
			{Mu: 18.599315897826585, Sigma: 8.2560858372981105},
			{Mu: 16.847380169537821, Sigma: 8.1795711714645751},
		},
	},
}

// TestRateTeams_WeightsCorners rates the two normalization corners of the
// golden weights scenario, a team whose weights are all equal and a team of one
// member, against the pinned reference run in the shape of TestRateTeams_Reference.
func TestRateTeams_WeightsCorners(t *testing.T) {
	t.Parallel()

	for _, tc := range weightCornerCases {
		t.Run(tc.scenario, func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model, Mu(tc.mu), Sigma(tc.sigma))
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			teams := newcomers(tc.mu, tc.sigma, tc.sizes)

			got, err := system.RateTeams(teams, rating.Match{Ranks: tc.ranks, Weights: tc.weights})
			if err != nil {
				t.Fatalf("RateTeams: %v", err)
			}

			within(t, flatten(got), tc.expected, rateTolerance)
		})
	}
}
