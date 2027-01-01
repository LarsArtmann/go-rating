package davidson

import (
	"math"
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
)

// tieHalfWeight is the weight of a tie beside a win in the likelihood equations.
const tieHalfWeight = 0.5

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

// prepared validates data and spreads its counts over the first-seen order:
// wins, ties, per-competitor totals, and the comparison graph.
func prepared[K comparable](data *Dataset[K]) (*comparisons[K], error) {
	if err := rejectNoGames(data); err != nil {
		return nil, err
	}

	size := len(data.roster.Competitors())
	counts := &comparisons[K]{
		competitors: data.roster.Competitors(),
		wins:        square(size),
		ties:        square(size),
		winsTotal:   make([]float64, size),
		tiesTotal:   make([]float64, size),
		tiesAll:     float64(data.tieCount),
		gamesAll:    float64(data.games),
	}
	counts.spread(data)

	if err := counts.rejectDisconnected(data); err != nil {
		return nil, err
	}

	return counts, nil
}

// rejectNoGames returns the rejection of a dataset without games, a nil one
// or an empty one, and nil when the dataset holds a game.
func rejectNoGames[K comparable](data *Dataset[K]) error {
	switch {
	case data == nil:
		return errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset is nil, so there is nothing to estimate; "+
				"record at least one game with Add or AddTie first")
	case data.games == 0:
		return errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset holds 0 competitors and 0 games, "+
				"so there is nothing to estimate; record at least one game with Add or AddTie first")
	}

	return nil
}

// rejectDisconnected returns the rejection of a comparison graph that does
// not link every competitor to every other, and nil when the graph is
// connected.
func (c *comparisons[K]) rejectDisconnected(data *Dataset[K]) error {
	if c.connected() {
		return nil
	}

	return errorcontext.Of(ErrDisconnected,
		"the comparison graph over %d competitors and %d games (%d ties) is not connected, "+
			"so the abilities cannot all be estimated; record games that connect "+
			"every competitor to the others",
		len(c.competitors), data.games, data.tieCount)
}

// spread fills the win and tie matrices and the per-competitor totals from
// the counted games.
func (c *comparisons[K]) spread(data *Dataset[K]) {
	position := fit.Positions(data.roster.Competitors())

	for i, winner := range data.roster.Competitors() {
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

		switch {
		case c.winsTotal[i]+c.tiesTotal[i] == 0:
			return errorcontext.Of(
				ErrNoFiniteEstimate,
				"competitor %v never wins or ties, but every competitor needs a win or tie and a loss or tie",
				competitor,
			)
		case losses+c.tiesTotal[i] == 0:
			return errorcontext.Of(
				ErrNoFiniteEstimate,
				"competitor %v never loses or ties, but every competitor needs a win or tie and a loss or tie",
				competitor,
			)
		}
	}

	return nil
}

// worthRoots holds the square root of every competitor's worth; a
// competitor that has no skill is rejected.
func (c *comparisons[K]) worthRoots(skills map[K]Skill) ([]float64, error) {
	ordered, err := fit.InOrder(c.competitors, skills, ErrMissingSkill)
	if err != nil {
		return nil, err
	}

	roots := make([]float64, len(ordered))
	for i, skill := range ordered {
		roots[i] = math.Exp(skill.Ability / 2)
	}

	return roots, nil
}

// skills turns the fitted square roots of worths into the abilities of the
// competitors.
func (c *comparisons[K]) skills(roots []float64) map[K]Skill {
	return fit.By(c.competitors, abilities(roots), ability)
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
