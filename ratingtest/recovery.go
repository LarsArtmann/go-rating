package ratingtest

import (
	"math"
	"math/rand/v2"
	"sort"
	"testing"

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
func Recovery[S rating.Skill](t testing.TB, system rating.System[S], want float64) {
	t.Helper()

	rng := rand.New(rand.NewPCG(recoverySeed, recoverySeed))
	strengths := trueStrengths()
	skills := newcomers(system.Newcomer(), recoveryCompetitors)

	for range recoveryMatches {
		a, b := sampleMatch(rng)

		m := rating.Match{}
		if rng.Float64() > winProbability(strengths[a], strengths[b]) {
			m = rating.Match{Ranks: []int{1, 0}}
		}

		rated, err := system.Rate([]S{skills[a], skills[b]}, m)
		if err != nil {
			t.Fatalf("Rate returned an error: %v", err)
		}

		skills[a], skills[b] = rated[0], rated[1]
	}

	got := spearman(scores(skills), strengths)
	if math.IsNaN(got) || math.IsInf(got, 0) {
		t.Fatalf(
			"no order could be recovered because the scores do not vary: Spearman's rank correlation is %v, want at least %v",
			got,
			want,
		)
	}

	if got < want {
		t.Errorf("recovered the true ranking with Spearman's rank correlation %v, want at least %v", got, want)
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

// pearson returns the correlation coefficient of x and y.
func pearson(x, y []float64) float64 {
	var sx, sy, sxx, syy, sxy float64

	n := float64(len(x))
	for i := range x {
		sx += x[i]
		sy += y[i]
		sxx += x[i] * x[i]
		syy += y[i] * y[i]
		sxy += x[i] * y[i]
	}

	cov := sxy - sx*sy/n
	vx := sxx - sx*sx/n
	vy := syy - sy*sy/n

	return cov / math.Sqrt(vx*vy)
}

// ranks returns the ranks of values, starting at 1, with average ranks for ties.
func ranks(values []float64) []float64 {
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}

	sort.Slice(order, func(i, j int) bool { return values[order[i]] < values[order[j]] })

	result := make([]float64, len(values))
	for i := 0; i < len(order); {
		j := i
		for j+1 < len(order) && values[order[j+1]] == values[order[i]] {
			j++
		}

		for k := i; k <= j; k++ {
			result[order[k]] = float64(i+j)/2 + 1
		}

		i = j + 1
	}

	return result
}
