// This file holds the predictions an OpenSkill system makes before a match: win and draw probabilities, the expected score and the conservative ranking key.

package openskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/mathx"
)

// PredictWin returns the probability of each team winning the match.
func (o *OpenSkill) PredictWin(teams [][]Skill) ([]float64, error) {
	sides, err := o.sidesFor(teams)
	if err != nil {
		return nil, err
	}

	if len(sides) == 2 {
		win := o.pairWin(sides[0], sides[1])

		return []float64{win, 1 - win}, nil
	}

	wins, total := make([]float64, len(sides)), 0.0
	for i, a := range sides {
		for _, b := range sides {
			wins[i] += o.pairWin(a, b)
		}

		wins[i] = (wins[i] - selfWin) / float64(len(sides)-1) // a team also beat itself, at one half
		total += wins[i]
	}

	for i := range wins {
		wins[i] /= total
	}

	return wins, nil
}

// pairWin returns the probability that side a beats side b.
func (o *OpenSkill) pairWin(a, b side) float64 {
	return mathx.NormalCDF((a.mu - b.mu) / o.pairScale(a, b))
}

// pairScale returns the standard deviation of the performance difference of two sides.
func (o *OpenSkill) pairScale(a, b side) float64 {
	return math.Sqrt(2*o.beta*o.beta + a.sigmaSquared + b.sigmaSquared)
}

// PredictDraw returns the probability that the match ends in a draw.
func (o *OpenSkill) PredictDraw(teams [][]Skill) (float64, error) {
	sides, err := o.sidesFor(teams)
	if err != nil {
		return 0, err
	}

	players, sum := 0, 0.0
	for _, team := range teams {
		players += len(team)
	}
	// The margin within which a result counts as a draw, for that many players.
	margin := math.Sqrt(float64(players)) * o.beta * mathx.NormalCDFInverse((1+1/float64(players))/2)

	for i, a := range sides {
		for _, b := range sides[i+1:] {
			scale := o.pairScale(a, b)
			sum += mathx.NormalCDF((margin-a.mu+b.mu)/scale) - mathx.NormalCDF((b.mu-a.mu-margin)/scale)
		}
	}

	return sum / float64(len(sides)*(len(sides)-1)/2), nil
}

// ExpectedScore returns each side's probability of winning the match. With
// two sides it is the probability of beating the other side; with more than
// two sides the probabilities are normalized to sum to one.
func (o *OpenSkill) ExpectedScore(s []Skill) ([]float64, error) { return o.PredictWin(singles(s)) }

// WinProbability returns the probability that a beats b when draws are impossible.
func (o *OpenSkill) WinProbability(a, b Skill) float64 {
	wins, err := o.PredictWin(singles([]Skill{a, b}))
	if err != nil {
		return 0
	}

	return wins[0]
}

// DrawProbability returns the probability that a match between a and b is a draw.
func (o *OpenSkill) DrawProbability(a, b Skill) float64 {
	draw, err := o.PredictDraw(singles([]Skill{a, b}))
	if err != nil {
		return 0
	}

	return draw
}

// Ordinal returns the conservative ranking key of the skill.
func (o *OpenSkill) Ordinal(s Skill) float64 { return s.Mu - ordinalSigmas*s.Sigma }
