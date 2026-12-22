// This file holds the win predictor controls of the conformance suite: the
// rating.WinPredictor control system, the failing predictor control, and the test that exercises them.

package ratingtest

import (
	"fmt"
	"math"
	"testing"
)

// failingPredictor fails to predict three-side matches for an unrelated reason.
type failingPredictor struct{ correct }

func (p failingPredictor) ExpectedScore(skills []score) ([]float64, error) {
	if len(skills) == 3 {
		return nil, fmt.Errorf("prediction failed for %d sides", len(skills))
	}

	return p.correct.ExpectedScore(skills)
}

// bradleyTerry is the Bradley-Terry win probability that a beats b.
func bradleyTerry(a, b score) float64 { return 1 / (1 + math.Exp(b.Score()-a.Score())) }

// noDraws is a draw probability of zero.
func noDraws(a, b score) float64 { return 0 }

// capped caps the Bradley-Terry probability at 0.4, so equal skills are not a coin flip.
func capped(a, b score) float64 { return math.Min(0.4, bradleyTerry(a, b)) }

// reversed swaps the Bradley-Terry arguments, so the loser of a duel is the favourite.
func reversed(a, b score) float64 { return 1 / (1 + math.Exp(a.Score()-b.Score())) }

// nanDraw answers NaN for equal skills and zero otherwise, so only the range
// check of the win predictor case can catch it: a NaN draw between two
// different skills already fails the symmetry check of the rated win.
func nanDraw(a, b score) float64 {
	if a.Score() == b.Score() {
		return math.NaN()
	}

	return 0
}

// firstSideDraws answers 0.25 only when the first side has the higher score.
func firstSideDraws(a, b score) float64 {
	if a.Score() > b.Score() {
		return 0.25
	}

	return 0
}

// winPredictorControl implements rating.WinPredictor with two swappable formulas.
type winPredictorControl struct {
	correct

	win  func(a, b score) float64
	draw func(a, b score) float64
}

func (p winPredictorControl) WinProbability(a, b score) float64 { return p.win(a, b) }

func (p winPredictorControl) DrawProbability(a, b score) float64 { return p.draw(a, b) }

// winPredictor builds a win predictor control from a win and a draw formula.
func winPredictor(win, draw func(a, b score) float64) winPredictorControl {
	return winPredictorControl{correct: newCorrect(), win: win, draw: draw}
}

func TestAcceptsDeclinedPrediction(t *testing.T) {
	t.Parallel()

	assertCases(t, failedCases(t, declining{newCorrect()}))
	// An error that does not wrap ErrUnsupported is a defect of the predictor.
	assertCases(t, failedCases(t, failingPredictor{newCorrect()}), "predictor")
}
