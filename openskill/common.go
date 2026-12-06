// Package openskill implements the Weng-Lin Bayesian approximation models for
// online ranking, in the form used by the OpenSkill reference implementation.
package openskill

import (
	"cmp"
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

// modelConfig holds the two numbers every Weng-Lin model shares.
type modelConfig struct {
	beta  float64 // the performance noise shared by every model
	kappa float64 // the floor that keeps variances positive
}

// squad is one side of a match: its members' skills, its finishing rank and,
// optionally, each member's contribution weight (nil means every member counts fully).
type squad struct {
	skills  []Skill
	rank    int
	weights []float64
}

// teamRating is a squad as the Weng-Lin models see it: the sum of the members'
// means and the sum of the members' variances.
type teamRating struct {
	mu           float64
	sigmaSquared float64
}

// rater is the update rule of one Weng-Lin model.
type rater interface {
	// rate returns the posterior squads, in the order given, for squads sorted
	// by ascending rank where ties keep input order. Input squads are not modified.
	rate(cfg *modelConfig, squads []squad) []squad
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

// teamRatings returns one teamRating per squad, summing the members' means
// and the members' squared sigmas.
func teamRatings(squads []squad) []teamRating {
	ratings := make([]teamRating, 0, len(squads))
	for _, s := range squads {
		var tr teamRating
		for _, skill := range s.skills {
			tr.mu += skill.Mu
			tr.sigmaSquared += skill.Sigma * skill.Sigma
		}

		ratings = append(ratings, tr)
	}

	return ratings
}

// sortSquads returns a new slice holding the squads in ascending rank order;
// squads of equal rank keep their input order.
func sortSquads(squads []squad) []squad {
	sorted := slices.Clone(squads)
	slices.SortStableFunc(sorted, func(a, b squad) int { return cmp.Compare(a.rank, b.rank) })

	return sorted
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
// x - t, or its linear limit when the distribution function underflows.
func v(x, t float64) float64 {
	xt := x - t

	denominator := mathx.NormalCDF(xt)
	if denominator < machineEpsilon {
		return -xt
	}

	return mathx.NormalPDF(xt) / denominator
}

// w is the W function of Weng and Lin (2011).
func w(x, t float64) float64 {
	xt := x - t
	if mathx.NormalCDF(xt) < machineEpsilon {
		if x < 0 {
			return unitW
		}

		return 0
	}

	vx := v(x, t)

	return vx * (vx + xt)
}

// tieMass is the probability mass b between -t and t of a normal centred at
// the magnitude of x; it drives both tilde functions.
func tieMass(x, t float64) float64 {
	xx := max(x, -x)

	return mathx.NormalCDF(t-xx) - mathx.NormalCDF(-t-xx)
}

// vt is the tilde V function: V with the truncated margin of a draw.
func vt(x, t float64) float64 {
	b := tieMass(x, t)
	if b < tieFloor {
		if x < 0 {
			return -x - t
		}

		return -x + t
	}

	xx := max(x, -x)

	a := mathx.NormalPDF(-t-xx) - mathx.NormalPDF(t-xx)
	if x < 0 {
		return -a / b
	}

	return a / b
}

// wt is the tilde W function: W with the truncated margin of a draw.
func wt(x, t float64) float64 {
	b := tieMass(x, t)
	if b < machineEpsilon {
		return unitW
	}

	xx := max(x, -x)
	numerator := (t-xx)*mathx.NormalPDF(t-xx) + (t+xx)*mathx.NormalPDF(-t-xx)

	return numerator/b + vt(x, t)*vt(x, t)
}

var _ rating.Uncertain = Skill{}
