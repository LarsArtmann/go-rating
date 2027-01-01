// Package openskill implements the Weng-Lin Bayesian approximation models for
// online ranking, in the form used by the OpenSkill reference implementation.
package openskill

import (
	"slices"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// Skill is an OpenSkill rating: the mean and standard deviation of a
// competitor's skill on the model's scale.
type Skill struct {
	Mu    float64 `json:"mu"`
	Sigma float64 `json:"sigma"`
}

// Score returns the mean skill.
func (s Skill) Score() float64 { return s.Mu }

// Uncertainty returns the standard deviation of the skill.
func (s Skill) Uncertainty() float64 { return s.Sigma }

// modelConfig holds the numbers every Weng-Lin model shares, the performance
// noise and the variance floor, and the two numbers only some models read,
// the draw margin of the two Thurstone-Mosteller models and the window size
// of the two partial pairings.
type modelConfig struct {
	beta    float64 // the performance noise shared by every model
	kappa   float64 // the floor that keeps variances positive
	epsilon float64 // the draw margin of the two Thurstone-Mosteller models
	window  int     // the window size of the two partial pairings
}

// side is one side of a match as every Weng-Lin model sees it: its members'
// prior skills, its collective rating (the summed means and the summed
// variances of its members), its finishing rank and, optionally, each
// member's contribution weight rescaled onto the range weightFloor to
// weightCeiling (nil counts every member as weightFloor).
type side struct {
	teamRating

	skills  []Skill
	rank    int
	weights []float64
}

// teamRating is the collective rating of a side as the Weng-Lin models see
// it: the sum of the members' means and the sum of the members' variances.
type teamRating struct {
	mu           float64
	sigmaSquared float64
}

// rater is the update rule of one Weng-Lin model.
type rater interface {
	// rate returns the posterior sides, in the order given, for sides sorted
	// by ascending rank where ties keep input order. Input sides are not modified.
	rate(cfg *modelConfig, sides []side) []side
}

// Named constants for the approximations in the V and W functions.
const (
	// machineEpsilon is the gap between 1 and the next larger float64; a normal
	// distribution value below it counts as an underflow.
	machineEpsilon = 2.220446049250313e-16
	// tieFloor is the probability mass below which the truncated V function
	// falls back to its linear approximation.
	tieFloor = 1e-5
	// unitW is the value W takes when the distribution function underflows.
	unitW = 1.0
)

// ratingOf returns the collective rating of the members of a side: the sum
// of their means and the sum of their squared sigmas, in member order.
func ratingOf(skills []Skill) teamRating {
	var summed teamRating
	for _, skill := range skills {
		summed.mu += skill.Mu
		summed.sigmaSquared += skill.Sigma * skill.Sigma
	}

	return summed
}

// Named constants for the weight normalization the models share.
const (
	// weightFloor is the smallest contribution weight after normalization.
	weightFloor = 1.0
	// weightCeiling is the largest contribution weight after normalization.
	weightCeiling = 2.0
	// zeroSourceRange stands in for the spread of weights that are all equal,
	// matching the reference implementation's handling of a zero range.
	zeroSourceRange = 0.0001
)

// normalizeWeights rescales one team's contribution weights onto the range
// weightFloor to weightCeiling the way the reference implementation does: a
// single-member team gets the ceiling, and a team whose weights are all equal
// gets the floor for everyone.
func normalizeWeights(weights []float64) []float64 {
	if len(weights) == 1 {
		return []float64{weightCeiling}
	}

	sourceMinimum := slices.Min(weights)
	sourceMaximum := slices.Max(weights)

	sourceRange := sourceMaximum - sourceMinimum
	if sourceRange == 0 {
		sourceRange = zeroSourceRange
	}

	targetRange := weightCeiling - weightFloor

	scaled := make([]float64, len(weights))
	for i, value := range weights {
		scaled[i] = (value-sourceMinimum)/sourceRange*targetRange + weightFloor
	}

	return scaled
}

// v is the V function of Weng and Lin (2011): the inverse Mills ratio of
// meanDifference - t, or its linear limit when the distribution function
// underflows.
func v(meanDifference, t float64) float64 {
	marginExcess := meanDifference - t

	denominator := mathx.NormalCDF(marginExcess)
	if denominator < machineEpsilon {
		return -marginExcess
	}

	return mathx.NormalPDF(marginExcess) / denominator
}

// w is the W function of Weng and Lin (2011).
func w(meanDifference, t float64) float64 {
	marginExcess := meanDifference - t
	if mathx.NormalCDF(marginExcess) < machineEpsilon {
		if meanDifference < 0 {
			return unitW
		}

		return 0
	}

	vx := v(meanDifference, t)

	return vx * (vx + marginExcess)
}

// tieMass is the probability mass b between -t and t of a normal centred at
// the magnitude of meanDifference; it drives both tilde functions.
func tieMass(meanDifference, t float64) float64 {
	absoluteDifference := max(meanDifference, -meanDifference)

	return mathx.NormalCDF(t-absoluteDifference) - mathx.NormalCDF(-t-absoluteDifference)
}

// vt is the tilde V function: V with the truncated margin of a draw.
func vt(meanDifference, t float64) float64 {
	b := tieMass(meanDifference, t)
	if b < tieFloor {
		if meanDifference < 0 {
			return -meanDifference - t
		}

		return -meanDifference + t
	}

	absoluteDifference := max(meanDifference, -meanDifference)

	a := mathx.NormalPDF(-t-absoluteDifference) - mathx.NormalPDF(t-absoluteDifference)
	if meanDifference < 0 {
		return -a / b
	}

	return a / b
}

// wt is the tilde W function: W with the truncated margin of a draw.
func wt(meanDifference, t float64) float64 {
	b := tieMass(meanDifference, t)
	if b < machineEpsilon {
		return unitW
	}

	absoluteDifference := max(meanDifference, -meanDifference)
	numerator := (t-absoluteDifference)*mathx.NormalPDF(t-absoluteDifference) +
		(t+absoluteDifference)*mathx.NormalPDF(-t-absoluteDifference)

	return numerator/b + vt(meanDifference, t)*vt(meanDifference, t)
}

var _ rating.Uncertain = Skill{Mu: 0, Sigma: 0}
