package davidson

import (
	"fmt"
	"math"
	"slices"
)

const (
	tieHalfWeight        = 0.5   // weight of a tie beside a win in the likelihood equations
	defaultTolerance     = 1e-10 // largest relative change still called converged
	defaultMaxIterations = 1000  // fixed-point updates a fit runs at most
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
	counts := &comparisons[K]{
		competitors: data.competitors,
		wins:        square(size),
		ties:        square(size),
		winsTotal:   make([]float64, size),
		tiesTotal:   make([]float64, size),
		tiesAll:     float64(data.tieCount),
		gamesAll:    float64(data.games),
	}
	counts.spread(data)

	if !counts.connected() {
		return nil, ErrDisconnected
	}

	return counts, nil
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

// logLikelihood sums the log chance of every counted game at roots and tie.
func (c *comparisons[K]) logLikelihood(roots []float64, tie float64) float64 {
	total := 0.0

	for i := range roots {
		for opponent := i + 1; opponent < len(roots); opponent++ {
			divisor := denominator(roots[i]*roots[i], roots[opponent]*roots[opponent], tie)
			if c.wins[i][opponent] > 0 {
				total += c.wins[i][opponent] * math.Log(roots[i]*roots[i]/divisor)
			}

			if c.wins[opponent][i] > 0 {
				total += c.wins[opponent][i] * math.Log(roots[opponent]*roots[opponent]/divisor)
			}

			if c.ties[i][opponent] > 0 {
				total += c.ties[i][opponent] * math.Log(tie*roots[i]*roots[opponent]/divisor)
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
