// This file holds the predictions a TrueSkill system makes before a match:
// the quality of a pairing, the conservative leaderboard value and the
// expected score, win and draw probabilities of two competitors.
package trueskill

import (
	"fmt"
	"math"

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
	// by beta, and noMatrixEntry is the value of a cell that stays empty.
	performancePairs, noMatrixEntry = 2.0, 0.0
)

// *TrueSkill forecasts matches, so it satisfies both prediction contracts.
var (
	_ rating.Predictor[Skill]    = (*TrueSkill)(nil)
	_ rating.WinPredictor[Skill] = (*TrueSkill)(nil)
)

// Quality returns the quality of a match between the teams, with every member
// at full participation: a value from 0 to 1 that is the probability of a draw
// in the model, so a pairing of equals is near 1 and a hopeless one near 0.
// Fewer than two teams, an empty team, a non-finite skill or a match the
// arithmetic cannot evaluate give 0.
func (t *TrueSkill) Quality(teams [][]Skill) float64 {
	means, deviations, a, ok := comparisonMatrix(teams)
	if !ok {
		return noQuality
	}

	scaled := crossProduct(a, len(means), nil, t.beta*t.beta)
	middle := crossProduct(a, len(means), deviations, fullParticipation)
	addTo(middle, scaled)
	// The mean vector enters on both sides of the form, so they coincide.
	start := rowSums(a, len(means), means)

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
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio < noQuality {
		return noQuality
	}

	return math.Exp(qualityExponent*quadratic) * math.Sqrt(ratio)
}

// comparisonMatrix returns the means and deviations of all members and the
// comparison matrix with one row per adjacent pair of teams and one column
// per member, plus one for each member of the earlier team and minus one for
// each of the later one. It reports false for fewer than two teams, an empty
// team or a non-finite skill.
func comparisonMatrix(teams [][]Skill) (means, deviations []float64, a []float64, ok bool) {
	for _, team := range teams {
		if len(team) == 0 {
			return nil, nil, nil, false
		}

		for _, skill := range team {
			if !finite(skill.Mu) || !finite(skill.Sigma) {
				return nil, nil, nil, false
			}

			means = append(means, skill.Mu)
			deviations = append(deviations, skill.Sigma*skill.Sigma)
		}
	}

	if len(teams) < leastTeams {
		return nil, nil, nil, false
	}

	starts := teamStarts(teams)

	a = make([]float64, (len(teams)-1)*len(means))
	for pair := range teams[:len(teams)-1] {
		for k := starts[pair]; k < starts[pair+1]; k++ {
			a[pair*len(means)+k] = earlierTerm
		}

		for k := starts[pair+1]; k < starts[pair+2]; k++ {
			a[pair*len(means)+k] = laterTerm
		}
	}

	return means, deviations, a, true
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

// crossProduct returns factor times aᵀ d a, the symmetric matrix of the
// products of the rows of the comparison matrix a, each member contributing
// its entry of d, or full participation when d is nil. addTo adds the
// matrix from to the matrix to, entry by entry.
func crossProduct(a []float64, n int, d []float64, factor float64) []float64 {
	pairs := len(a) / n

	out := make([]float64, pairs*pairs)
	for i := range pairs {
		for j := i; j < pairs; j++ {
			sum := noMatrixEntry

			for k := range n {
				weight := fullParticipation
				if d != nil {
					weight = d[k]
				}

				sum += a[i*n+k] * weight * a[j*n+k]
			}

			out[i*pairs+j], out[j*pairs+i] = factor*sum, factor*sum
		}
	}

	return out
}

func addTo(to, from []float64) {
	for i := range from {
		to[i] += from[i]
	}
}

// rowSums returns the rectangular matrix a of rows by cols times the vector
// v of length cols.
func rowSums(a []float64, cols int, v []float64) []float64 {
	out := make([]float64, len(a)/cols)
	for i := range out {
		for k := range v {
			out[i] += a[i*cols+k] * v[k]
		}
	}

	return out
}

// qualityParts returns the quadratic form startᵀ middle⁻¹ start and the
// determinants of scaled and middle, square matrices of the order of start,
// or false when one is singular or the elimination is not finite.
func qualityParts(scaled, middle, start []float64) (form, detScaled, detMiddle float64, ok bool) {
	// Elimination overwrites its right-hand side with the solution.
	rhs := append([]float64(nil), start...)
	n := len(start)

	detScaled, ok = eliminate(scaled, n, nil)
	if !ok {
		return
	}

	detMiddle, ok = eliminate(middle, n, rhs)
	if !ok {
		return
	}

	solveUpper(middle, n, rhs)

	for i := range start {
		form += start[i] * rhs[i]
	}

	ok = finite(form)

	return
}

// eliminate reduces the square matrix a of order n to upper triangular form
// in place by Gaussian elimination with partial pivoting, doing the same to
// the right-hand side b unless it is nil. It returns the determinant, and
// false when a pivot is not positive, which for these positive definite
// matrices means singular.
func eliminate(a []float64, n int, b []float64) (float64, bool) {
	det := fullParticipation

	for col := range n {
		pivot := largestPivot(a, n, col)
		if !(a[pivot*n+col] > noQuality) || !finite(a[pivot*n+col]) {
			return noQuality, false
		}

		if pivot != col {
			swapRows(a, n, b, pivot, col)

			det = -det
		}

		det *= a[col*n+col]
		removeBelow(a, n, b, col)
	}

	return det, true
}

// largestPivot returns the row at or below col whose entry in col is largest.
func largestPivot(a []float64, n, col int) int {
	best := col
	for row := col + 1; row < n; row++ {
		if math.Abs(a[row*n+col]) > math.Abs(a[best*n+col]) {
			best = row
		}
	}

	return best
}

// swapRows exchanges rows i and j of a, and of b when it is not nil.
func swapRows(a []float64, n int, b []float64, i, j int) {
	for k := range n {
		a[i*n+k], a[j*n+k] = a[j*n+k], a[i*n+k]
	}

	if b != nil {
		b[i], b[j] = b[j], b[i]
	}
}

// removeBelow subtracts from every row below col a multiple of row col that
// clears its entry in col, in a and likewise in b.
func removeBelow(a []float64, n int, b []float64, col int) {
	for row := col + 1; row < n; row++ {
		factor := a[row*n+col] / a[col*n+col]
		for k := col; k < n; k++ {
			a[row*n+k] -= factor * a[col*n+k]
		}

		if b != nil {
			b[row] -= factor * b[col]
		}
	}
}

// solveUpper solves a x = b by back substitution over the upper triangular a
// of order n, storing x in b.
func solveUpper(a []float64, n int, b []float64) {
	for row := n - 1; row >= 0; row-- {
		for k := row + 1; k < n; k++ {
			b[row] -= a[row*n+k] * b[k]
		}

		b[row] /= a[row*n+row]
	}
}

// Expose returns the conservative leaderboard value of s, its mean minus as
// many standard deviations as the initial mean is initial standard
// deviations, so a newcomer's value is 0.
func (t *TrueSkill) Expose(s Skill) float64 {
	return s.Mu - (t.mu/t.sigma)*s.Sigma
}

// ExpectedScore returns the expected score of two individual competitors: a
// win scores 1 and a draw half a point, so the two values sum to 1. Any
// other number of sides gives an error wrapping rating.ErrUnsupported, a
// non-finite skill one wrapping rating.ErrNonFiniteSkill.
func (t *TrueSkill) ExpectedScore(skills []Skill) ([]float64, error) {
	if len(skills) != leastTeams {
		return nil, fmt.Errorf("trueskill: %w: expected score needs %d competitors, got %d",
			rating.ErrUnsupported, leastTeams, len(skills))
	}

	a, b := skills[earlierIndex], skills[laterIndex]
	if !finite(a.Mu) || !finite(a.Sigma) || !finite(b.Mu) || !finite(b.Sigma) {
		return nil, fmt.Errorf("trueskill: %w: mean or deviation is not finite", rating.ErrNonFiniteSkill)
	}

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
// performances over its standard deviation.
func (t *TrueSkill) WinProbability(a, b Skill) float64 {
	return mathx.NormalCDF((a.Mu - b.Mu) / t.performanceSpread(a, b))
}

// DrawProbability returns the probability that a and b draw, which depends
// only on their uncertainties, not on their means.
func (t *TrueSkill) DrawProbability(a, b Skill) float64 {
	return t.drawWithin(t.drawMargin(), t.performanceSpread(a, b))
}
