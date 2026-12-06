// This file holds the safeguarded step of the Davidson fit: the proposal of new worths, its damping, and the halving that keeps the log-likelihood from falling.

package davidson

import (
	"math"
	"slices"
)

const (
	startWorth          = 1.0 // worth every competitor starts the iteration at
	initialTieParameter = 0.5 // starting tie parameter: half the tied-game share, or all of it without ties
	dampingHalvings     = 20  // times a likelihood-lowering step is halved before the fit is called stationary
	dampingFactor       = 0.5 // fraction of the way to the proposal a damped step moves
)

// iterate runs the damped fixed-point updates until the values settle, the
// likelihood stalls at a stationary point, or the update limit is reached.
func (c *comparisons[K]) iterate(f fitter) ([]float64, float64, bool) {
	roots := slices.Repeat([]float64{startWorth}, len(c.competitors))

	tie := initialTieParameter
	if c.tiesAll > 0 {
		tie = initialTieParameter * c.tiesAll / c.gamesAll
	}

	likelihood := c.logLikelihood(roots, tie)

	var (
		next    []float64
		settled bool
	)
	for range f.maxIterations {
		next, tie, likelihood, settled = c.damp(roots, tie, likelihood, f.tolerance)
		roots = next

		if settled {
			return roots, tie, true
		}
	}

	return roots, tie, false
}

// damp takes one fixed-point step from the current point and, while the step
// lowers the likelihood, halves it towards that point; it reports whether the
// fit may stop: at a settled step, or at a stationary point nothing improves from.
func (c *comparisons[K]) damp(roots []float64, tie, likelihood, tolerance float64) ([]float64, float64, float64, bool) {
	proposed, nextTie, proposedLL := c.propose(roots, tie)
	for range dampingHalvings + 1 {
		if proposedLL < likelihood {
			proposed, nextTie, proposedLL = c.halve(roots, proposed, tie, nextTie)

			continue
		}

		change := relative(nextTie, tie)
		for i, root := range proposed {
			change = math.Max(change, relative(root*root, roots[i]*roots[i]))
		}

		return proposed, nextTie, proposedLL, change <= tolerance
	}

	return roots, tie, likelihood, true
}

// halve moves the proposal half the way back towards the current point.
func (c *comparisons[K]) halve(roots, proposed []float64, tie, proposedTie float64) ([]float64, float64, float64) {
	for i, root := range roots {
		proposed[i] = root + dampingFactor*(proposed[i]-root)
	}

	proposedTie = tie + dampingFactor*(proposedTie-tie)

	return proposed, proposedTie, c.logLikelihood(proposed, proposedTie)
}

// relative measures how far a value moved relative to where it was.
func relative(value, was float64) float64 {
	if was > 0 {
		return math.Abs(value-was) / was
	}

	return math.Abs(value - was)
}

// propose evaluates both fixed-point equations at one point, so no update
// reads a worth or tie parameter that the same step has already changed.
func (c *comparisons[K]) propose(roots []float64, tie float64) ([]float64, float64, float64) {
	updated := make([]float64, len(roots))
	expected := 0.0

	for i := range updated {
		opponents := 0.0

		for opponent := range roots {
			if opponent == i {
				continue
			}

			games := c.wins[i][opponent] + c.wins[opponent][i] + c.ties[i][opponent]
			divisor := denominator(roots[i]*roots[i], roots[opponent]*roots[opponent], tie)

			opponents += games * (roots[i] + tieHalfWeight*tie*roots[opponent]) / divisor
			if opponent > i {
				expected += games * roots[i] * roots[opponent] / divisor
			}
		}

		updated[i] = (c.winsTotal[i] + tieHalfWeight*c.tiesTotal[i]) / opponents
	}

	nextTie := c.tiesAll / expected

	return updated, nextTie, c.logLikelihood(updated, nextTie)
}
