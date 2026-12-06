package davidson

import (
	"fmt"
	"math"
	"slices"
)

const (
	startWorth           = 1.0   // worth every competitor starts the iteration at
	initialTieParameter  = 0.5   // starting tie parameter: half the tied-game share, or all of it without ties
	tieHalfWeight        = 0.5   // weight of a tie beside a win in the likelihood equations
	defaultTolerance     = 1e-10 // largest relative change still called converged
	defaultMaxIterations = 1000  // fixed-point updates a fit runs at most
	dampingHalvings      = 20    // times a likelihood-lowering step is halved before the fit is called stationary
	dampingFactor        = 0.5   // fraction of the way to the proposal a damped step moves
)

// comparisons holds the counted games spread over the first-seen order.
type comparisons[K comparable] struct {
	competitors []K
	wins        [][]float64
	ties        [][]float64
	winsTotal   []float64
	tiesTotal   []float64
	tiesAll     float64
	gamesAll    float64
}

// validate rejects a tolerance outside (0, 1) or an iteration limit below one.
func (f *fitter) validate() error {
	if math.IsInf(f.tolerance, 0) || math.IsNaN(f.tolerance) || f.tolerance <= 0 || f.tolerance >= 1 {
		return fmt.Errorf("%w: tolerance is %v", ErrInvalidOption, f.tolerance)
	}

	if f.maxIterations < 1 {
		return fmt.Errorf("%w: iteration limit is %d", ErrInvalidOption, f.maxIterations)
	}

	return nil
}

// prepared validates data and spreads its counts over the first-seen order:
// wins, ties, per-competitor totals, and the comparison graph.
func prepared[K comparable](data *Dataset[K]) (*comparisons[K], error) {
	if data == nil || data.games == 0 {
		return nil, ErrNoGames
	}

	if data.broken {
		return nil, ErrSelfComparison
	}

	size := len(data.competitors)
	c := &comparisons[K]{
		competitors: data.competitors,
		gamesAll:    float64(data.games),
		tiesAll:     float64(data.tieCount),
		winsTotal:   make([]float64, size),
		tiesTotal:   make([]float64, size),
	}
	c.wins, c.ties = square(size), square(size)
	c.spread(data)

	if !c.connected() {
		return nil, ErrDisconnected
	}

	return c, nil
}

// spread fills the win and tie matrices and the per-competitor totals from
// the counted games.
func (c *comparisons[K]) spread(data *Dataset[K]) {
	position := make(map[K]int, len(data.competitors))
	for i, competitor := range data.competitors {
		position[competitor] = i
	}

	for i, winner := range data.competitors {
		for loser, count := range data.counts[winner] {
			c.wins[i][position[loser]] = float64(count)
			c.winsTotal[i] += float64(count)
		}

		for opponent, count := range data.ties[winner] {
			c.ties[i][position[opponent]] = float64(count)
			c.tiesTotal[i] += float64(count)
		}
	}
}

// finiteEstimates rejects a competitor that has neither a win nor a tie, or
// neither a loss nor a tie: its ability would drift to minus or plus infinity.
func (c *comparisons[K]) finiteEstimates() error {
	for i, competitor := range c.competitors {
		losses := 0.0
		for j := range c.competitors {
			losses += c.wins[j][i]
		}

		if c.winsTotal[i]+c.tiesTotal[i] == 0 || losses+c.tiesTotal[i] == 0 {
			return fmt.Errorf("%w: competitor %v", ErrNoFiniteEstimate, competitor)
		}
	}

	return nil
}

// worthRoots holds the square root of every competitor's worth; a
// competitor that has no skill is rejected.
func (c *comparisons[K]) worthRoots(skills map[K]Skill) ([]float64, error) {
	roots := make([]float64, len(c.competitors))
	for i, competitor := range c.competitors {
		skill, known := skills[competitor]
		if !known {
			return nil, fmt.Errorf("%w: competitor %v", ErrMissingSkill, competitor)
		}

		roots[i] = math.Exp(skill.Ability / 2)
	}

	return roots, nil
}

// result turns the fitted square roots of worths and the tie parameter into
// the abilities of the competitors.
func (c *comparisons[K]) result(roots []float64, tie float64) Result[K] {
	logs := abilities(roots)

	skills := make(map[K]Skill, len(c.competitors))
	for i, competitor := range c.competitors {
		skills[competitor] = Skill{Ability: logs[i]}
	}

	return Result[K]{Skills: skills, Tie: tie}
}

// square allocates a size by size matrix of zeros.
func square(size int) [][]float64 {
	matrix := make([][]float64, size)
	for i := range matrix {
		matrix[i] = make([]float64, size)
	}

	return matrix
}

// connected reports whether breadth-first search from the first competitor
// reaches every competitor.
func (c *comparisons[K]) connected() bool {
	reached := make([]bool, len(c.competitors))
	reached[0] = true

	frontier := []int{0}
	for len(frontier) > 0 {
		var next []int

		for _, i := range frontier {
			for j := range c.competitors {
				if !reached[j] && (c.wins[i][j] > 0 || c.wins[j][i] > 0 || c.ties[i][j] > 0) {
					reached[j] = true
					next = append(next, j)
				}
			}
		}

		frontier = next
	}

	return !slices.Contains(reached, false)
}

// iterate runs the damped fixed-point updates until the values settle, the
// likelihood stalls at a stationary point, or the update limit is reached.
func (c *comparisons[K]) iterate(f fitter) ([]float64, float64, bool) {
	roots := slices.Repeat([]float64{startWorth}, len(c.competitors))

	tie := initialTieParameter
	if c.tiesAll > 0 {
		tie = initialTieParameter * c.tiesAll / c.gamesAll
	}

	likelihood, settled := c.logLikelihood(roots, tie), false
	for range f.maxIterations {
		if roots, tie, likelihood, settled = c.damp(roots, tie, likelihood, f.tolerance); settled {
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

		for j := range roots {
			if j == i {
				continue
			}

			games := c.wins[i][j] + c.wins[j][i] + c.ties[i][j]
			divisor := denominator(roots[i]*roots[i], roots[j]*roots[j], tie)

			opponents += games * (roots[i] + tieHalfWeight*tie*roots[j]) / divisor
			if j > i {
				expected += games * roots[i] * roots[j] / divisor
			}
		}

		updated[i] = (c.winsTotal[i] + tieHalfWeight*c.tiesTotal[i]) / opponents
	}

	nextTie := c.tiesAll / expected

	return updated, nextTie, c.logLikelihood(updated, nextTie)
}

// logLikelihood sums the log chance of every counted game at roots and tie.
func (c *comparisons[K]) logLikelihood(roots []float64, tie float64) float64 {
	total := 0.0

	for i := range roots {
		for j := i + 1; j < len(roots); j++ {
			divisor := denominator(roots[i]*roots[i], roots[j]*roots[j], tie)
			if c.wins[i][j] > 0 {
				total += c.wins[i][j] * math.Log(roots[i]*roots[i]/divisor)
			}

			if c.wins[j][i] > 0 {
				total += c.wins[j][i] * math.Log(roots[j]*roots[j]/divisor)
			}

			if c.ties[i][j] > 0 {
				total += c.ties[i][j] * math.Log(tie*roots[i]*roots[j]/divisor)
			}
		}
	}

	return total
}

// abilities converts square roots of worths to abilities: twice their
// logarithms, shifted so that they sum to zero; a root of zero stays at minus infinity.
func abilities(roots []float64) []float64 {
	logs := make([]float64, len(roots))
	sum, kept := 0.0, 0

	for i, root := range roots {
		logs[i] = 2 * math.Log(root)
		if !math.IsInf(logs[i], 0) {
			sum, kept = sum+logs[i], kept+1
		}
	}

	for i := range logs {
		logs[i] -= sum / float64(kept)
	}

	return logs
}
