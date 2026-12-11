package trueskill

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// rateReferenceTolerance is how closely a posterior must match the value the
// Python reference implementation computes: the Go schedule stops once its
// messages settle within delta, a fixed two-pass reference does not, so the
// two agree to about 1.4e-6 on the three-side case, well within 1e-5.
const rateReferenceTolerance = 1e-5

// TestDefault checks that Default yields Microsoft's newcomer settings.
func TestDefault(t *testing.T) {
	t.Parallel()

	newcomer := Default().Newcomer()
	if newcomer.Mu != 25.0 {
		t.Errorf("Newcomer mean = %v, want 25", newcomer.Mu)
	}

	if newcomer.Sigma != 25.0/3.0 {
		t.Errorf("Newcomer deviation = %v, want %v", newcomer.Sigma, 25.0/3.0)
	}
}

// TestNew checks that New applies valid options and rejects out-of-range ones.
func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("options applied", func(t *testing.T) {
		t.Parallel()

		system, err := New(Mu(10), Sigma(2), Beta(1), Tau(0), DrawProbability(0))
		if err != nil {
			t.Fatalf("New returned an error: %v", err)
		}

		if got := system.Newcomer(); got.Mu != 10 || got.Sigma != 2 {
			t.Errorf("Newcomer = %v, want mean 10 and deviation 2", got)
		}
	})
	t.Run("draw probability 0.9 accepted", func(t *testing.T) {
		t.Parallel()

		if _, err := New(DrawProbability(0.9)); err != nil {
			t.Errorf("New returned an error: %v", err)
		}
	})

	for _, tc := range invalidOptionCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := New(tc.option); !errors.Is(err, ErrInvalidOption) {
				t.Errorf("New returned %v, want an error wrapping ErrInvalidOption", err)
			}
		})
	}
}

// optionCase is one setting New must reject with ErrInvalidOption.
type optionCase struct {
	name   string
	option Option
}

// invalidOptionCases lists every setting outside its valid range.
func invalidOptionCases() []optionCase {
	inf, nan := math.Inf(1), math.NaN()

	return []optionCase{
		{"NaN mean", Mu(nan)},
		{"zero sigma", Sigma(0)},
		{"negative sigma", Sigma(-1)},
		{"infinite sigma", Sigma(inf)},
		{"NaN sigma", Sigma(nan)},
		{"zero beta", Beta(0)},
		{"negative beta", Beta(-1)},
		{"NaN beta", Beta(nan)},
		{"negative tau", Tau(-0.001)},
		{"negative draw probability", DrawProbability(-0.1)},
		{"draw probability of 1", DrawProbability(1)},
		{"draw probability above 1", DrawProbability(1.5)},
		{"NaN draw probability", DrawProbability(nan)},
		{"infinite draw probability", DrawProbability(inf)},
	}
}

// rejectCase is one Rate call that must fail and yield no skills.
type rejectCase struct {
	name   string
	skills []Skill
	match  rating.Match
	want   error
}

// rateRejectCases lists every Rate call the package must reject.
func rateRejectCases() []rejectCase {
	newcomer := Skill{25, 25.0 / 3}
	pair := []Skill{newcomer, newcomer}

	return []rejectCase{
		{"one side", pair[:1], rating.Match{}, rating.ErrTooFewSides},
		{"ranks of the wrong length", pair, rating.Match{Ranks: []int{0}}, rating.ErrRankCount},
		{"negative rank", pair, rating.Match{Ranks: []int{0, -1}}, rating.ErrNegativeRank},
		{"NaN skill", []Skill{{math.NaN(), 25.0 / 3}, newcomer}, rating.Match{}, rating.ErrInvalidSkill},
		{"zero sigma", []Skill{{25, 0}, newcomer}, rating.Match{}, rating.ErrInvalidSkill},
		{"weight of 1.5", pair, rating.Match{Weights: [][]float64{{1.5}, {1}}}, rating.ErrInvalidWeight},
		{"weight of -0.5", pair, rating.Match{Weights: [][]float64{{-0.5}, {1}}}, rating.ErrInvalidWeight},
	}
}

// TestRate_Rejects checks that Rate refuses invalid input and returns nothing.
func TestRate_Rejects(t *testing.T) {
	t.Parallel()

	for _, tc := range rateRejectCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Default().Rate(tc.skills, tc.match)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Rate returned %v, want an error wrapping %v", err, tc.want)
			}

			if got != nil {
				t.Errorf("Rate returned %d skills with an error, want nil", len(got))
			}
		})
	}
}

// TestRateTeams_Rejects checks the two shape errors RateTeams reports itself.
func TestRateTeams_Rejects(t *testing.T) {
	t.Parallel()

	t.Run("empty team", func(t *testing.T) {
		t.Parallel()

		teams := [][]Skill{{{25, 25.0 / 3}}, {}}

		_, err := Default().RateTeams(teams, rating.Match{})
		if !errors.Is(err, rating.ErrUnsupported) {
			t.Fatalf("RateTeams returned %v, want an error wrapping ErrUnsupported", err)
		}
	})
	t.Run("weight row of the wrong length", func(t *testing.T) {
		t.Parallel()

		teams := [][]Skill{{{25, 25.0 / 3}}, {{25, 25.0 / 3}}}
		m := rating.Match{Weights: [][]float64{{1, 1}, {1}}}

		_, err := Default().RateTeams(teams, m)
		if !errors.Is(err, rating.ErrWeightCount) {
			t.Fatalf("RateTeams returned %v, want an error wrapping ErrWeightCount", err)
		}
	})
}

// TestRate_ThreeSides compares a three-way free-for-all, one winner over two
// tied players, with the Python reference implementation.
func TestRate_ThreeSides(t *testing.T) {
	t.Parallel()

	skills := make([]Skill, 3)
	for i := range skills {
		skills[i] = Default().Newcomer()
	}

	got, err := Default().Rate(skills, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate returned an error: %v", err)
	}

	want := []Skill{
		{30.109298802762087, 6.7352451863181448},
		{22.44266151436333, 5.9720072445458126},
		{22.448039682874569, 5.9741296487332081},
	}
	if len(got) != len(want) {
		t.Fatalf("Rate returned %d skills, want %d", len(got), len(want))
	}

	for i, w := range want {
		if math.Abs(got[i].Mu-w.Mu) > rateReferenceTolerance ||
			math.Abs(got[i].Sigma-w.Sigma) > rateReferenceTolerance {
			t.Errorf("skill %d: got %v ± %v, want %v ± %v", i, got[i].Mu, got[i].Sigma, w.Mu, w.Sigma)
		}
	}
}

// TestNewcomer_Independent checks newcomers are equal and independent values.
func TestNewcomer_Independent(t *testing.T) {
	t.Parallel()

	system := Default()

	first, second := system.Newcomer(), system.Newcomer()
	if first != second {
		t.Fatalf("two newcomers differ: %v and %v", first, second)
	}

	first.Mu = 100
	first.Sigma = 0

	if third := system.Newcomer(); third != second {
		t.Errorf("changing a newcomer changed the next one: %v, want %v", third, second)
	}
}

// fuzzSeeds lists skill pairs with means and deviations of every shape the
// validation and the schedule must cope with.
func fuzzSeeds() [][4]float64 {
	return [][4]float64{
		{25, 25.0 / 3, 25, 25.0 / 3},
		{math.NaN(), 25.0 / 3, 25, 25.0 / 3},
		{math.Inf(1), 25.0 / 3, 25, 25.0 / 3},
		{25, math.Inf(-1), 25, 25.0 / 3},
		{25, 0, 25, 25.0 / 3},
		{25, -1, 25, 25.0 / 3},
		{1e300, 1e300, -1e300, -1e300},
		{-1e300, 1e-300, 1e300, 25.0 / 3},
		{0, math.SmallestNonzeroFloat64, 0, math.MaxFloat64},
	}
}

// FuzzRate checks Rate on two skills with a bare match never panics: it must
// return an error or two skills with finite means and positive finite
// deviations.
func FuzzRate(f *testing.F) {
	for _, s := range fuzzSeeds() {
		f.Add(s[0], s[1], s[2], s[3])
	}

	f.Fuzz(func(t *testing.T, mu1, sigma1, mu2, sigma2 float64) {
		got, err := Default().Rate([]Skill{{mu1, sigma1}, {mu2, sigma2}}, rating.Match{})
		if err != nil {
			return
		}

		if len(got) != 2 {
			t.Fatalf("Rate returned %d skills, want 2 or an error", len(got))
		}

		for i, skill := range got {
			if math.IsNaN(skill.Mu) || math.IsInf(skill.Mu, 0) {
				t.Errorf("skill %d has a non-finite mean %v", i, skill.Mu)
			}

			if !mathx.Finite(skill.Sigma) || !(skill.Sigma > 0) {
				t.Errorf("skill %d has a deviation %v that is not finite and positive", i, skill.Sigma)
			}
		}
	})
}

// Example rates a win between two newcomers and prints their new means.
func Example() {
	system := Default()

	rated, err := system.Rate([]Skill{system.Newcomer(), system.Newcomer()}, rating.Match{})
	if err != nil {
		fmt.Println("Rating failed:", err)

		return
	}

	fmt.Printf("%.2f %.2f\n", rated[0].Mu, rated[1].Mu)
	// Output: 29.40 20.60
}
