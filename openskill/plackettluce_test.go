// This file pins the reduction of the sums of the Plackett-Luce model: outside plQuotientLimit every sum is reduced by its largest quotient, which leaves the result unchanged where the unreduced sum is finite.

package openskill

import (
	"math"
	"slices"
	"testing"
)

// reductionCases are matches of one-member teams at the reference sigma,
// with their means in finishing order, the first team first. reduced says
// whether the quotients leave plQuotientLimit; agreement is the least number
// of significant digits the reduced result owes the unreduced one, and 0
// asks for equality bit for bit. Every unreduced sum here is finite.
var reductionCases = []struct {
	name      string
	means     []float64
	ranks     []int // nil: the finishing order is the input order
	reduced   bool
	agreement int
}{
	{"two sides within the limit", []float64{7000, 25}, nil, false, 0},
	{"two sides below zero within the limit", []float64{-7000, 25}, nil, false, 0},
	{"a strong winner at 9000", []float64{9000, 25}, nil, true, 12},
	{"a strong winner about to overflow", []float64{9340, 25}, nil, true, 12},
	{"a weak loser", []float64{25, -9000}, nil, true, 12},
	{"a weak winner", []float64{-9000, 25}, nil, true, 12},
	{"three sides with a tie within the limit", []float64{7000, 25, 25}, []int{0, 1, 1}, false, 0},
	{"three sides with a tie reduced", []float64{9800, 25, 25}, []int{0, 1, 1}, true, 12},
}

// TestPlackettLuce_ReducedSumsAgree proves that reducing every sum by its
// largest quotient does not change the model: within the limit nothing is
// reduced, and outside it the posterior skills still agree with those of the
// unreduced sums to at least 12 significant digits, while every reduced sum
// lies between 1 and the number of sides, so that none of them can overflow
// or vanish.
func TestPlackettLuce_ReducedSumsAgree(t *testing.T) {
	t.Parallel()

	system := Default()
	cfg := &system.modelConfig

	for _, tc := range reductionCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sides := reductionSides(system, tc.means, tc.ranks)
			scale := plC(cfg, sides)
			terms := plTermsOf(sides, scale)

			if reduced := terms.exponentials == nil; reduced != tc.reduced {
				t.Fatalf("quotients %v: reduced = %v, want %v", terms.quotients, reduced, tc.reduced)
			}

			if tc.reduced {
				checkReducedSums(t, terms)
			}

			got := flattened(plRate(cfg, sides, scale, terms))
			want := flattened(plRate(cfg, sides, scale, plUnshifted(sides, terms.quotients)))

			agree(t, tc.agreement, got, want)
		})
	}
}

// agree fails the test unless got equals want bit for bit when agreement is
// 0, and otherwise within agreement significant digits.
func agree(t *testing.T, agreement int, got, want []Skill) {
	t.Helper()

	if agreement == 0 {
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want the unreduced result %v bit for bit", got, want)
		}

		return
	}

	withinSignificant(t, got, want, agreement)
}

// reductionSides returns the sides of one-member teams of the means, with the
// ranks, as the model asks for them: in ascending rank order, ties keeping
// the input order, which the order of the means already is.
func reductionSides(system *OpenSkill, means []float64, ranks []int) []side {
	teams := make([][]Skill, len(means))
	for i, mean := range means {
		teams[i] = []Skill{{Mu: mean, Sigma: system.sigma}}
	}

	return buildSides(teams, ranks, nil, system.tau)
}

// flattened returns the skill of every one-member side, in order.
func flattened(sides []side) []Skill {
	skills := make([]Skill, len(sides))
	for i, s := range sides {
		skills[i] = s.skills[0]
	}

	return skills
}

// checkReducedSums fails the test unless every reduced sum lies between 1 and
// the number of sides.
func checkReducedSums(t *testing.T, terms plTerms) {
	t.Helper()

	for q, sum := range terms.sums {
		if sum < 1 || sum > float64(len(terms.sums)) {
			t.Errorf("sum %d is %v, want between 1 and %d", q, sum, len(terms.sums))
		}
	}
}

// withinSignificant fails the test when a got skill deviates from want by more
// than digits significant digits, on its mean or on its deviation.
func withinSignificant(t *testing.T, got, want []Skill, digits int) {
	t.Helper()

	tolerance := math.Pow(10, -float64(digits))

	for i := range want {
		pairs := [][2]float64{{got[i].Mu, want[i].Mu}, {got[i].Sigma, want[i].Sigma}}
		for _, pair := range pairs {
			larger := math.Max(math.Abs(pair[0]), math.Abs(pair[1]))
			if math.Abs(pair[0]-pair[1]) > tolerance*larger {
				t.Errorf("skill %d: got %v, want %v within %d significant digits", i, got[i], want[i], digits)
			}
		}
	}
}
