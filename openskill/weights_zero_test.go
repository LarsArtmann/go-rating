// This file pins what a weight of 0 means on all five models: the weights of a
// team are read relative to each other and are rescaled onto the range 1 to 2,
// so a 0 is the floor weight 1 and not an absence.

package openskill

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// zeroWeightCases holds, per model and per result, the flattened posterior of a
// two-member team of newcomers against a one-member team, the team carrying the
// weights {0, 1} and the single member the weight 1, once winning and once
// losing. The values are the output of the pinned openskill.py reference
// (commit 65a675d21d9a0d5405731385e83be9aa781537ec) at 17 significant digits,
// as the run that python3 /home/lars/.cache/go-rating/refs/run_t184.py prints
// at the reference defaults.
var zeroWeightCases = []struct {
	name     string
	model    Model
	ranks    []int
	expected []Skill
}{
	{
		name: "plackett-luce, team of two wins", model: PlackettLuce, ranks: []int{0, 1},
		expected: []Skill{
			{25.746116583375226, 8.2072981685697712},
			{26.492233166750452, 8.0788673442957677},
			{24.626941708312387, 8.2892629632250348},
		},
	},
	{
		name: "plackett-luce, team of two loses", model: PlackettLuce, ranks: []int{1, 0},
		expected: []Skill{
			{21.291508023802919, 8.2072981685697712},
			{23.14575401190146, 8.270765748003555},
			{32.416983952394162, 8.1543457878183254},
		},
	},
	{
		name: "bradley-terry-full, team of two wins", model: BradleyTerryFull, ranks: []int{0, 1},
		expected: []Skill{
			{25.746116583375226, 8.2072981685697712},
			{26.492233166750452, 8.0788673442957677},
			{24.626941708312387, 8.2892629632250348},
		},
	},
	{
		name: "bradley-terry-full, team of two loses", model: BradleyTerryFull, ranks: []int{1, 0},
		expected: []Skill{
			{21.291508023802919, 8.2072981685697712},
			{23.14575401190146, 8.270765748003555},
			{32.416983952394162, 8.1543457878183254},
		},
	},
	{
		name: "bradley-terry-partial, team of two wins", model: BradleyTerryPartial, ranks: []int{0, 1},
		expected: []Skill{
			{25.746116583375226, 8.2072981685697712},
			{26.492233166750452, 8.0788673442957677},
			{24.626941708312387, 8.2892629632250348},
		},
	},
	{
		name: "bradley-terry-partial, team of two loses", model: BradleyTerryPartial, ranks: []int{1, 0},
		expected: []Skill{
			{21.291508023802919, 8.2072981685697712},
			{23.14575401190146, 8.270765748003555},
			{32.416983952394162, 8.1543457878183254},
		},
	},
	{
		name: "thurstone-mosteller-full, team of two wins", model: ThurstoneMostellerFull, ranks: []int{0, 1},
		expected: []Skill{
			{25.525377505363565, 8.1496778710778788},
			{26.05075501072713, 7.9613510107131962},
			{24.737311247318218, 8.2691389265077255},
		},
	},
	{
		name: "thurstone-mosteller-full, team of two loses", model: ThurstoneMostellerFull, ranks: []int{1, 0},
		expected: []Skill{
			{15.945372042617098, 7.5207810241188531},
			{20.472686021308547, 7.9376802688705954},
			{43.109255914765804, 7.1570418820755419},
		},
	},
	{
		name: "thurstone-mosteller-partial, team of two wins", model: ThurstoneMostellerPartial, ranks: []int{0, 1},
		expected: []Skill{
			{25.820065099479361, 8.2852829551384151},
			{26.640130198958722, 8.2365307262539513},
			{24.589967450260318, 8.3166465829669942},
		},
	},
	{
		name: "thurstone-mosteller-partial, team of two loses", model: ThurstoneMostellerPartial, ranks: []int{1, 0},
		expected: []Skill{
			{21.945810365853383, 8.2459297315235087},
			{23.472905182926691, 8.289956152661853},
			{31.108379268293238, 8.2092782288358119},
		},
	},
}

// TestRateTeams_ZeroWeightCountsOne pins, on every model, what the weight 0 of
// one member of a two-member team means. The weights of a team are read
// relative to each other and are rescaled onto the range 1 to 2, so {0, 1}
// becomes {1, 2}: the member with the 0 counts the floor weight 1 and not an
// absence. It keeps, exactly, the posterior that nil weights give it, and its
// mean moves off the prior. Its partner, rescaled onto the weight 2, moves
// twice as far from the prior as under the all-equal weights {0.5, 0.5} when
// the team wins and half as far when it loses, and the team's two mean changes
// sum to 1.5 times the nil-weights sum on a win and 0.75 times on a loss,
// never zero. Every relation compares two rated runs of this package with each
// other; the expected vector of each row is the reference run's output.
func TestRateTeams_ZeroWeightCountsOne(t *testing.T) {
	t.Parallel()

	for _, tc := range zeroWeightCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			rate := func(weights [][]float64) [][]Skill {
				teams := newcomers(25, 25.0/3, []int{2, 1})

				rated, err := system.RateTeams(teams, rating.Match{Ranks: tc.ranks, Weights: weights})
				if err != nil {
					t.Fatalf("RateTeams: %v", err)
				}

				return rated
			}

			weighted := rate([][]float64{{0, 1}, {1}})
			withNil := rate(nil)
			withEqual := rate([][]float64{{0.5, 0.5}, {1}})

			within(t, flatten(weighted), tc.expected, rateTolerance)

			zeroed, partner := weighted[0][0], weighted[0][1]
			prior := system.Newcomer()

			if zeroed != withNil[0][0] {
				t.Errorf("the member with the weight 0 rated (%v, %v), want the nil-weights posterior (%v, %v)",
					zeroed.Mu, zeroed.Sigma, withNil[0][0].Mu, withNil[0][0].Sigma)
			}

			if zeroed.Mu == prior.Mu {
				t.Errorf("the member with the weight 0 kept its prior mean %v, want a moved mean", prior.Mu)
			}

			// The measured relations against the all-equal weights and the nil
			// weights, the same on every model: the partner's shift doubles on
			// a win and halves on a loss, and the team's summed shift is 1.5
			// times the nil sum on a win and 0.75 times on a loss.
			partnerFactor, sumFactor := 2.0, 1.5
			if tc.ranks[0] != 0 {
				partnerFactor, sumFactor = 0.5, 0.75
			}

			shift, equalShift := partner.Mu-prior.Mu, withEqual[0][1].Mu-prior.Mu
			sum, nilSum := zeroed.Mu+partner.Mu-2*prior.Mu, withNil[0][0].Mu+withNil[0][1].Mu-2*prior.Mu

			if math.Abs(shift-partnerFactor*equalShift) > rateTolerance {
				t.Errorf("the partner moved %v from the prior, want %v times the all-equal shift %v",
					shift, partnerFactor, equalShift)
			}

			if math.Abs(sum-sumFactor*nilSum) > rateTolerance {
				t.Errorf("the team's mean changes sum to %v, want %v times the nil-weights sum %v",
					sum, sumFactor, nilSum)
			}
		})
	}
}
