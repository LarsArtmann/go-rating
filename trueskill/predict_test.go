// This file checks the first-place prediction of a TrueSkill match of any
// number of teams: the closed forms of equal matches, the duel's exact win
// probability, golden values from an independent python3 script, the inputs
// it rejects and a seeded Monte Carlo cross-check.

package trueskill

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// predictWinThreeEqual is the first-place probability of each of three equal
// newcomers, printed with 17 significant digits by an independent python3
// script of the same integral.
const predictWinThreeEqual = 0.33333333333333337

// predictWinFiveUnequal lists the first-place probabilities of the five
// unequal golden teams of goldenFiveUnequal, in team order, printed with 17
// significant digits by an independent python3 script of the same integral.
var predictWinFiveUnequal = []float64{
	0.0089852651903507934,
	0.0095742724244290631,
	0.47492750109085058,
	0.031003954577772427,
	0.47550900671659724,
}

// monteCarloSeed and monteCarloStream seed the fixed generator of the Monte
// Carlo cross-check, and monteCarloSamples is its sample size and
// monteCarloSigmas the width of the interval around each sampled frequency.
const (
	monteCarloSeed    = 20261227
	monteCarloStream  = 179
	monteCarloSamples = 400000
	monteCarloSigmas  = 3.0
)

// goldenFiveUnequal returns the five unequal golden teams: a newcomer, a
// skill of mean 30 and deviation 5, a team of means 20 and 28, a skill of
// mean 35 and deviation 4, and a team of means 22 and 26.
func goldenFiveUnequal() [][]Skill {
	return [][]Skill{
		{newcomerSkill()},
		{rated(30, 5)},
		{rated(20, 7), rated(28, 6)},
		{rated(35, 4)},
		{rated(22, 8), rated(26, 5)},
	}
}

// checkShares requires the probabilities of a prediction to be positive and
// to sum to 1 within the tight tolerance.
func checkShares(t *testing.T, probabilities []float64) {
	t.Helper()

	sum := 0.0

	for _, probability := range probabilities {
		if !(probability > 0) || probability >= 1 {
			t.Errorf("PredictWin gave %g, want a probability strictly between 0 and 1", probability)
		}

		sum += probability
	}

	if math.Abs(sum-1) > tightTolerance {
		t.Errorf("PredictWin values sum to %g, want 1", sum)
	}
}

// TestPredictWin_Basics pins the closed forms of the prediction: equal
// matches split the first place, two teams give exactly the duel's win
// probability, and the values of the golden match are positive and sum to 1.
func TestPredictWin_Basics(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("equal sides split the win", func(t *testing.T) {
		t.Parallel()

		for _, sides := range []int{3, 4, 5} {
			probabilities, err := ts.PredictWin(freeForAll(sides))
			if err != nil {
				t.Fatalf("PredictWin returned an error: %v", err)
			}

			share := 1.0 / float64(sides)

			for team, probability := range probabilities {
				if math.Abs(probability-share) > tightTolerance {
					t.Errorf("PredictWin of %d equal sides gave team %d %g, want %g", sides, team, probability, share)
				}
			}
		}
	})
	t.Run("two teams give the duel win probability", func(t *testing.T) {
		t.Parallel()

		a, b := rated(30, 8.333), newcomerSkill()

		probabilities, err := ts.PredictWin([][]Skill{{a}, {b}})
		if err != nil {
			t.Fatalf("PredictWin returned an error: %v", err)
		}

		want := ts.WinProbability(a, b)
		if probabilities[0] != want || probabilities[1] != 1-want {
			t.Errorf("PredictWin = %v, want exactly the duel's %g and 1-%g", probabilities, want, want)
		}
	})
	t.Run("golden probabilities are positive and sum to one", func(t *testing.T) {
		t.Parallel()

		probabilities, err := Default().PredictWin(goldenFiveUnequal())
		if err != nil {
			t.Fatalf("PredictWin returned an error: %v", err)
		}

		checkShares(t, probabilities)
	})
}

// TestPredictWin_Golden checks the prediction against the values an
// independent python3 script computed for the same integral and printed with
// 17 significant digits, at the tight tolerance.
func TestPredictWin_Golden(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("three equal newcomers", func(t *testing.T) {
		t.Parallel()

		probabilities, err := ts.PredictWin(freeForAll(3))
		if err != nil {
			t.Fatalf("PredictWin returned an error: %v", err)
		}

		for team, probability := range probabilities {
			if math.Abs(probability-predictWinThreeEqual) > tightTolerance {
				t.Errorf("PredictWin gave team %d %g, want %g", team, probability, predictWinThreeEqual)
			}
		}
	})
	t.Run("five unequal teams", func(t *testing.T) {
		t.Parallel()

		probabilities, err := ts.PredictWin(goldenFiveUnequal())
		if err != nil {
			t.Fatalf("PredictWin returned an error: %v", err)
		}

		if len(probabilities) != len(predictWinFiveUnequal) {
			t.Fatalf("PredictWin returned %d values, want %d", len(probabilities), len(predictWinFiveUnequal))
		}

		for team, probability := range probabilities {
			if math.Abs(probability-predictWinFiveUnequal[team]) > tightTolerance {
				t.Errorf("PredictWin gave team %d %g, want %g", team, probability, predictWinFiveUnequal[team])
			}
		}
	})
}

// predictWinCase describes a PredictWin call that must fail with want.
type predictWinCase struct {
	name  string
	teams [][]Skill
	want  error
}

// predictWinRejections lists the inputs PredictWin must reject: a match of
// fewer than two teams, an empty team and a skill the model cannot use.
func predictWinRejections() []predictWinCase {
	return []predictWinCase{
		{"no teams", nil, rating.ErrTooFewSides},
		{"one team", [][]Skill{newcomers(1)}, rating.ErrTooFewSides},
		{"empty team", [][]Skill{{}, newcomers(1)}, rating.ErrUnsupported},
		{"NaN mean", [][]Skill{{rated(math.NaN(), 25.0/3.0)}, {newcomerSkill()}}, rating.ErrInvalidSkill},
		{"zero deviation", [][]Skill{{rated(25, 0)}, {newcomerSkill()}}, rating.ErrInvalidSkill},
	}
}

// TestPredictWin_Rejections checks the shapes and the skills PredictWin
// rejects with errors wrapping the package's sentinels.
func TestPredictWin_Rejections(t *testing.T) {
	t.Parallel()

	ts := Default()

	for _, tt := range predictWinRejections() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := ts.PredictWin(tt.teams); !errors.Is(err, tt.want) {
				t.Errorf("PredictWin error = %v, want %v", err, tt.want)
			}
		})
	}
}

// monteCarloStats returns the mean and the standard deviation of every team's
// performance, computed here so the cross-check does not read the code under
// test.
func monteCarloStats(teams [][]Skill) ([]float64, []float64) {
	means, spreads := make([]float64, len(teams)), make([]float64, len(teams))

	for i, team := range teams {
		mean, variance := 0.0, float64(len(team))*defaultBeta*defaultBeta

		for _, skill := range team {
			mean += skill.Mu
			variance += skill.Sigma * skill.Sigma
		}

		means[i], spreads[i] = mean, math.Sqrt(variance)
	}

	return means, spreads
}

// TestPredictWin_MonteCarlo cross-checks the prediction against a seeded
// Monte Carlo sample of the same team performances: each sampled frequency
// must stay within three standard errors of the predicted probability.
func TestPredictWin_MonteCarlo(t *testing.T) {
	t.Parallel()

	ts := Default()
	teams := goldenFiveUnequal()

	probabilities, err := ts.PredictWin(teams)
	if err != nil {
		t.Fatalf("PredictWin returned an error: %v", err)
	}

	means, spreads := monteCarloStats(teams)
	random := rand.New(rand.NewPCG(monteCarloSeed, monteCarloStream))
	counts := make([]int, len(teams))

	for range monteCarloSamples {
		best, highest := 0, math.Inf(-1)

		for side, mean := range means {
			score := mean + spreads[side]*random.NormFloat64()
			if score > highest {
				best, highest = side, score
			}
		}

		counts[best]++
	}

	for side, probability := range probabilities {
		frequency := float64(counts[side]) / monteCarloSamples
		standardError := math.Sqrt(probability * (1 - probability) / monteCarloSamples)

		if math.Abs(frequency-probability) > monteCarloSigmas*standardError {
			t.Errorf("team %d sampled %g, PredictWin said %g, more than %g standard errors apart",
				side, frequency, probability, monteCarloSigmas)
		}
	}
}
