package ratingtest

import (
	"math"
	"math/rand/v2"
	"sort"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	matchranks "github.com/larsartmann/go-rating/internal/ranks"
	"github.com/larsartmann/go-rating/rating"
)

// Simulation parameters of Recovery.
const (
	// recoveryCompetitors is the number of simulated competitors.
	recoveryCompetitors = 16
	// recoveryOffset centres the true strengths around zero.
	recoveryOffset = 7.5
	// recoverySpacing is the distance between neighbouring true strengths.
	recoverySpacing = 0.5
	// recoveryMatches is the number of simulated matches.
	recoveryMatches = 3200
	// recoverySeed seeds the simulation's random source.
	recoverySeed = 1
)

// Recovery simulates matches between competitors of known strength, rates
// them with system, and fails the test when the final scores do not recover
// the true ranking: Spearman's rank correlation between score and true
// strength must be at least want.
func Recovery[S rating.Skill](tb testing.TB, system rating.System[S], want float64) {
	tb.Helper()

	//nolint:gosec // the seeded source is deterministic by design
	rng := rand.New(rand.NewPCG(recoverySeed, recoverySeed))
	strengths := trueStrengths()
	skills := newcomers(system.Newcomer(), recoveryCompetitors)

	playMatches(tb, system, rng, skills)

	got := spearman(scores(skills), strengths)
	if !mathx.Finite(got) {
		tb.Fatalf(
			"no order could be recovered because the scores do not vary: Spearman's rank correlation is %v, want at least %v",
			got,
			want,
		)
	}

	if got < want {
		tb.Errorf("recovered the true ranking with Spearman's rank correlation %v, want at least %v", got, want)
	}
}

// playMatches simulates recoveryMatches between pairs of competitors of known
// strength and updates their skills in place.
func playMatches[S rating.Skill](tb testing.TB, system rating.System[S], rng *rand.Rand, skills []S) {
	tb.Helper()

	strengths := trueStrengths()

	for range recoveryMatches {
		a, b := sampleMatch(rng)

		m := rating.Match{}
		if rng.Float64() > winProbability(strengths[a], strengths[b]) {
			m = rating.Match{Ranks: []int{1, 0}}
		}

		rated, err := system.Rate([]S{skills[a], skills[b]}, m)
		if err != nil {
			tb.Fatalf("Rate returned an error: %v", err)
		}

		skills[a], skills[b] = rated[0], rated[1]
	}
}

// trueStrengths returns the competitors' strengths on a logit scale.
func trueStrengths() []float64 {
	strengths := make([]float64, recoveryCompetitors)
	for i := range strengths {
		strengths[i] = (float64(i) - recoveryOffset) * recoverySpacing
	}

	return strengths
}

// sampleMatch returns two distinct competitors, chosen uniformly.
func sampleMatch(rng *rand.Rand) (int, int) {
	a := rng.IntN(recoveryCompetitors)

	b := rng.IntN(recoveryCompetitors - 1)
	if b >= a {
		b++
	}

	return a, b
}

// winProbability returns the probability that a strength beats another.
func winProbability(a, b float64) float64 {
	return 1 / (1 + math.Exp(b-a))
}

// scores returns the point estimates of skills.
func scores[S rating.Skill](skills []S) []float64 {
	values := make([]float64, len(skills))
	for i, s := range skills {
		values[i] = s.Score()
	}

	return values
}

// spearman returns the Pearson correlation of the ranks of x and y.
func spearman(x, y []float64) float64 {
	return pearson(ranks(x), ranks(y))
}

// pearson returns the correlation coefficient of xValues and yValues.
func pearson(xValues, yValues []float64) float64 {
	var sumX, sumY, sumXX, sumYY, sumXY float64

	count := float64(len(xValues))
	for i := range xValues {
		sumX += xValues[i]
		sumY += yValues[i]
		sumXX += xValues[i] * xValues[i]
		sumYY += yValues[i] * yValues[i]
		sumXY += xValues[i] * yValues[i]
	}

	covariance := sumXY - sumX*sumY/count
	xVariance := sumXX - sumX*sumX/count
	yVariance := sumYY - sumY*sumY/count

	return covariance / math.Sqrt(xVariance*yVariance)
}

// ranks returns the ranks of values, starting at 1, with average ranks for ties.
func ranks(values []float64) []float64 {
	order := matchranks.InputRanks(len(values))
	sort.Slice(order, func(i, j int) bool { return values[order[i]] < values[order[j]] })

	result := make([]float64, len(values))
	for i := 0; i < len(order); {
		tieEnd := i
		for tieEnd+1 < len(order) && values[order[tieEnd+1]] == values[order[i]] {
			tieEnd++
		}

		for k := i; k <= tieEnd; k++ {
			result[order[k]] = float64(i+tieEnd)/2 + 1
		}

		i = tieEnd + 1
	}

	return result
}
