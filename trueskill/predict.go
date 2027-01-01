// This file predicts a TrueSkill match of any number of teams before it is
// played: every team's first-place probability from the conditional
// one-dimensional integral of the model, evaluated on a fixed quadrature.

package trueskill

import (
	"fmt"
	"math"
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

const (
	// predictNodes is the number of equally spaced points at which the
	// first-place integral is evaluated: a fixed quadrature whose error a
	// test pins at 1e-12.
	predictNodes = 128
	// predictTailSigmas is how many team-performance standard deviations the
	// quadrature reaches beyond the means of the extreme teams, far enough
	// that the density it cuts off carries below 1e-15 of its mass.
	predictTailSigmas = 8.0
	// quadratureEnds is the number of ends of the quadrature whose node
	// weighs half, as the trapezoid rule weighs a grid's first and last
	// point.
	quadratureEnds = 2.0
	// emptyProduct is the product of distribution functions before any team
	// has entered it.
	emptyProduct = 1.0
)

// PredictWin returns the probability of each team taking first place in a
// match between the teams, with every member at full participation: the
// density of the team's performance times the distribution functions of all
// other teams, integrated over one dimension on a fixed quadrature, so the
// values sum to 1 up to the quadrature error. Two teams give exactly the win
// probability of the duel. Fewer than two teams, an empty team, a non-finite
// skill or a non-positive deviation is rejected, and a system that is nil or
// the zero value is rejected first.
func (t *TrueSkill) PredictWin(teams [][]Skill) ([]float64, error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	means, variances, err := teamPerformances(teams, t.beta)
	if err != nil {
		return nil, err
	}

	if len(teams) == leastTeams {
		win := t.duelWinProbability(teams, means)

		return []float64{win, oneScore - win}, nil
	}

	return firstPlaceProbabilities(means, variances), nil
}

// duelWinProbability returns the probability that the first of two teams
// takes first place: the distribution function of the difference of their
// team performances. The variance is accumulated over both teams the way
// WinProbability accumulates it, so teams of one member give exactly the
// duel's win probability.
func (t *TrueSkill) duelWinProbability(teams [][]Skill, means []float64) float64 {
	variance := float64(len(teams[earlierIndex])+len(teams[laterIndex])) * t.beta * t.beta

	for _, team := range teams {
		for _, skill := range team {
			variance += skill.Sigma * skill.Sigma
		}
	}

	difference := means[earlierIndex] - means[laterIndex]

	return mathx.NormalCDF(difference / math.Sqrt(variance))
}

// teamPerformances returns the mean and the variance of every team's
// performance at full participation: the member means summed, the member
// variances summed with beta squared per member. A match of fewer than two
// teams, an empty team or a skill the model cannot use is rejected.
func teamPerformances(teams [][]Skill, beta float64) ([]float64, []float64, error) {
	if len(teams) < leastTeams {
		return nil, nil, errorcontext.Of(rating.ErrTooFewSides, "the match has %s, it needs at least two",
			errorcontext.Count(len(teams), "team"))
	}

	var (
		means     = make([]float64, len(teams))
		variances = make([]float64, len(teams))
	)

	for i, team := range teams {
		mean, variance, err := teamPerformance(team, i, beta)
		if err != nil {
			return nil, nil, err
		}

		means[i], variances[i] = mean, variance
	}

	return means, variances, nil
}

// teamPerformance returns the mean and the variance of one team's performance
// at full participation, or an error for an empty team or a skill whose mean
// or deviation the model cannot use.
func teamPerformance(team []Skill, place int, beta float64) (float64, float64, error) {
	if len(team) == 0 {
		return 0, 0, errorcontext.Of(rating.ErrUnsupported, "team %d is empty, but every team needs a member", place)
	}

	mean, variance := 0.0, float64(len(team))*beta*beta

	for member, skill := range team {
		if err := checkSkill(skill, fmt.Sprintf("member %d of team %d", member, place)); err != nil {
			return 0, 0, err
		}

		mean += skill.Mu
		variance += skill.Sigma * skill.Sigma
	}

	return mean, variance, nil
}

// firstPlaceProbabilities integrates every team's first-place probability on
// the fixed quadrature: a uniform grid over the combined performance spread,
// whose nodes all teams share through prefix and suffix products.
func firstPlaceProbabilities(means, variances []float64) []float64 {
	spreads := spreadsOf(variances)
	lowest, spacing := quadrature(means, spreads)
	state := newQuadratureState(len(means))

	probabilities := make([]float64, len(means))

	for node := range predictNodes {
		weight := spacing
		if node == 0 || node == predictNodes-1 {
			weight = spacing / quadratureEnds
		}

		state.addPoint(probabilities, means, spreads, lowest+float64(node)*spacing, weight)
	}

	return probabilities
}

// quadrature returns the first grid point and the spacing of the fixed
// quadrature: a uniform grid over the span from the lowest team's low tail to
// the highest team's high tail, predictTailSigmas standard deviations beyond
// the means of the extreme teams.
func quadrature(means, spreads []float64) (float64, float64) {
	lowest, highest := math.Inf(1), math.Inf(-1)

	for side := range means {
		lowest = math.Min(lowest, means[side]-predictTailSigmas*spreads[side])
		highest = math.Max(highest, means[side]+predictTailSigmas*spreads[side])
	}

	return lowest, (highest - lowest) / (predictNodes - 1)
}

// spreadsOf returns the standard deviation of every team performance.
func spreadsOf(variances []float64) []float64 {
	out := make([]float64, len(variances))

	for i, variance := range variances {
		out[i] = math.Sqrt(variance)
	}

	return out
}

// quadratureState holds the scratch space one grid point fills: the
// distribution functions of all teams, their densities, and the products of
// the distribution functions of the teams before each one.
type quadratureState struct {
	below     []float64
	densities []float64
	prefixes  []float64
}

// newQuadratureState returns the scratch space for a match of sides teams.
func newQuadratureState(sides int) *quadratureState {
	return &quadratureState{
		below:     make([]float64, sides),
		densities: make([]float64, sides),
		prefixes:  make([]float64, sides),
	}
}

// addPoint adds one grid point's contribution to every team's first-place
// probability: its density at x times the product of the other teams'
// distribution functions at x, times the node weight.
func (s *quadratureState) addPoint(probabilities, means, spreads []float64, x, weight float64) {
	for side := range means {
		standard := (x - means[side]) / spreads[side]
		s.below[side] = mathx.NormalCDF(standard)
		s.densities[side] = mathx.NormalPDF(standard) / spreads[side]
	}

	running := emptyProduct

	for side, value := range s.below {
		s.prefixes[side] = running
		running *= value
	}

	suffix := emptyProduct

	for side, value := range slices.Backward(s.below) {
		probabilities[side] += weight * s.densities[side] * s.prefixes[side] * suffix
		suffix *= value
	}
}
