// This file holds the predictions a TrueSkill system makes before a match:
// the quality of a pairing, the conservative leaderboard value and the
// expected score, win and draw probabilities of two competitors.

package trueskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

const (
	// qualityExponent is the factor of the quadratic form in the quality.
	qualityExponent = -0.5
	// noQuality is the quality of a match that cannot be rated.
	noQuality = 0.0
	// drawShare is the score a side takes from a draw.
	drawShare = 0.5
	// oneScore is the score the two sides of a match share.
	oneScore = 1.0
	// duelMembers is the number of members of the two teams a duel compares.
	duelMembers = 2.0
	// performancePairs counts the two performances whose difference is scaled
	// by beta.
	performancePairs = 2.0
	// noDeviation is the initial deviation of a system nobody built.
	noDeviation = 0.0
	// zeroExpose is the leaderboard value of a system without an initial deviation.
	zeroExpose = 0.0
)

// *TrueSkill forecasts matches, so it satisfies both prediction contracts.
var (
	_ rating.Predictor[Skill]    = (*TrueSkill)(nil)
	_ rating.WinPredictor[Skill] = (*TrueSkill)(nil)
)

// Quality returns the quality of a match between the teams, with every member
// at full participation: a value from 0 to 1 that is the probability of a draw
// in the model, so a pairing of equals is near 1 and a hopeless one near 0.
// Fewer than two teams, an empty team, a non-finite skill, a match the
// arithmetic cannot evaluate or a system that is nil or the zero value give 0.
func (t *TrueSkill) Quality(teams [][]Skill) float64 {
	t = t.orZero()

	means, deviations, comparisons, ok := comparisonMatrix(teams)
	if !ok {
		return noQuality
	}

	scaled := crossProduct(comparisons, len(means), nil, t.beta*t.beta)
	middle := crossProduct(comparisons, len(means), deviations, fullParticipation)
	addTo(middle, scaled)
	// The mean vector enters on both sides of the form, so they coincide.
	start := rowSums(comparisons, len(means), means)

	quadratic, detScaled, detMiddle, ok := qualityParts(scaled, middle, start)
	if !ok {
		return noQuality
	}

	return qualityOf(quadratic, detScaled, detMiddle)
}

// qualityOf combines the quadratic form and the determinants into the
// quality, or 0 when the ratio of the determinants is not a valid variance.
func qualityOf(quadratic, detScaled, detMiddle float64) float64 {
	ratio := detScaled / detMiddle
	if !mathx.Finite(ratio) || ratio < noQuality {
		return noQuality
	}

	return math.Exp(qualityExponent*quadratic) * math.Sqrt(ratio)
}

// comparisonMatrix returns the means and deviations of all members and the
// comparison matrix with one row per adjacent pair of teams and one column
// per member, plus one for each member of the earlier team and minus one for
// each of the later one. It reports false for fewer than two teams, an empty
// team or a non-finite skill.
func comparisonMatrix(teams [][]Skill) ([]float64, []float64, []float64, bool) {
	means, deviations, ok := memberStats(teams)
	if !ok || len(teams) < leastTeams {
		return nil, nil, nil, false
	}

	return means, deviations, comparisonRows(teams, len(means)), true
}

// memberStats returns the means and squared deviations of all members, or
// false for an empty team or a non-finite skill.
func memberStats(teams [][]Skill) ([]float64, []float64, bool) {
	var (
		means      []float64
		deviations []float64
	)

	for _, team := range teams {
		if len(team) == 0 {
			return nil, nil, false
		}

		for _, skill := range team {
			if !mathx.Finite(skill.Mu) || !mathx.Finite(skill.Sigma) {
				return nil, nil, false
			}

			means = append(means, skill.Mu)
			deviations = append(deviations, skill.Sigma*skill.Sigma)
		}
	}

	return means, deviations, true
}

// comparisonRows returns the comparison matrix of the teams with one row per
// adjacent pair of teams and one column per member, with columns members in
// total: plus one for each member of the earlier team and minus one for each
// of the later one.
func comparisonRows(teams [][]Skill, members int) []float64 {
	starts := teamStarts(teams)

	rows := make([]float64, (len(teams)-1)*members)
	for pair := range teams[:len(teams)-1] {
		for member := starts[pair]; member < starts[pair+1]; member++ {
			rows[pair*members+member] = earlierTerm
		}

		for member := starts[pair+1]; member < starts[pair+2]; member++ {
			rows[pair*members+member] = laterTerm
		}
	}

	return rows
}

// teamStarts returns where each team's members begin in the flat order, with
// a closing entry one past the last member.
func teamStarts(teams [][]Skill) []int {
	starts := make([]int, len(teams)+1)
	for i, team := range teams {
		starts[i+1] = starts[i] + len(team)
	}

	return starts
}

// Expose returns the conservative leaderboard value of skill, its mean minus
// as many standard deviations as the initial mean is initial standard
// deviations, so a newcomer's value is 0. A system that is nil or the zero
// value has no initial deviation to scale by and answers 0.
func (t *TrueSkill) Expose(skill Skill) float64 {
	t = t.orZero()
	if t.sigma == noDeviation {
		return zeroExpose
	}

	return skill.Mu - (t.mu/t.sigma)*skill.Sigma
}

// ExpectedScore returns the expected score of two individual competitors: a
// win scores 1 and a draw half a point, so the two values sum to 1. A system
// that is nil or the zero value is rejected first, any other number of sides
// gives an error wrapping rating.ErrUnsupported, and a skill whose mean or
// deviation is not finite or whose deviation is not positive one wrapping
// rating.ErrInvalidSkill.
func (t *TrueSkill) ExpectedScore(skills []Skill) ([]float64, error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	if len(skills) != leastTeams {
		return nil, errorcontext.Of(rating.ErrUnsupported, "the expected score is for %s, but the match has %s",
			errorcontext.Count(leastTeams, "competitor"), errorcontext.Count(len(skills), "competitor"))
	}

	if err := checkCompetitors(skills); err != nil {
		return nil, err
	}

	a, b := skills[earlierIndex], skills[laterIndex]
	margin, spread := t.drawMargin(), t.performanceSpread(a, b)
	draw := t.drawWithin(margin, spread)
	win := mathx.NormalCDF((a.Mu - b.Mu - margin) / spread)

	return []float64{win + drawShare*draw, oneScore - win - drawShare*draw}, nil
}

// drawMargin returns the performance difference within which two players
// draw at the system's assumed draw probability.
func (t *TrueSkill) drawMargin() float64 {
	return drawMargin(t.drawProbability, duelMembers, t.beta)
}

// performanceSpread returns the standard deviation of the difference of the
// performances of a and b.
func (t *TrueSkill) performanceSpread(a, b Skill) float64 {
	return math.Sqrt(performancePairs*t.beta*t.beta + a.Sigma*a.Sigma + b.Sigma*b.Sigma)
}

// drawWithin returns the probability that a performance difference of
// standard deviation spread lies within plus or minus margin.
func (t *TrueSkill) drawWithin(margin, spread float64) float64 {
	return mathx.NormalCDF(margin/spread) - mathx.NormalCDF(-margin/spread)
}

// WinProbability returns the probability that a beats b when a draw is
// impossible: the distribution function of the difference of their expected
// performances over its standard deviation. A system that is nil or the zero
// value has no performance noise.
func (t *TrueSkill) WinProbability(a, b Skill) float64 {
	t = t.orZero()

	return mathx.NormalCDF((a.Mu - b.Mu) / t.performanceSpread(a, b))
}

// DrawProbability returns the probability that a and b draw, which depends
// only on their uncertainties, not on their means. A system that is nil or the
// zero value assumes no draw and answers 0.
func (t *TrueSkill) DrawProbability(a, b Skill) float64 {
	t = t.orZero()

	return t.drawWithin(t.drawMargin(), t.performanceSpread(a, b))
}
