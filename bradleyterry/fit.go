// This file holds the fit of the Bradley-Terry model: Hunter's minorization-maximization iteration over the counted comparisons of a dataset, and the log-likelihood of a set of abilities.

package bradleyterry

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
)

// Option changes one setting of a Fit call.
type Option func(*fit.Settings) error

// Tolerance returns an Option that sets the convergence tolerance.
func Tolerance(tol float64) Option {
	return fit.Tolerance(tol)
}

// MaxIterations returns an Option that sets the update limit.
func MaxIterations(n int) Option {
	return fit.MaxIterations(n)
}

// ability is the skill of one ability.
func ability(a float64) Skill {
	return Skill{Ability: a}
}

// Fit estimates the ability of every competitor on the natural-log scale of
// the worths, centred so that the abilities of all competitors sum to zero.
// A nil option, like an unusable one, is an error wrapping ErrInvalidOption.
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error) {
	settings, err := fit.Configure(options, ErrInvalidOption)
	if err != nil {
		return nil, err
	}

	competitors, wins, totals, err := prepared(data)
	if err != nil {
		return nil, err
	}

	if err := noMissingOutcomes(competitors, wins, totals); err != nil {
		return nil, err
	}

	worths, converged := settings.Iterate(len(totals), func(worths []float64) float64 {
		return step(wins, totals, worths)
	})
	if !converged {
		return nil, settings.NoConvergence(ErrNoConvergence)
	}

	return fit.By(competitors, fit.Abilities(worths), ability), nil
}

// noMissingOutcomes enforces Ford's condition: every competitor needs a win and a loss.
func noMissingOutcomes[K comparable](competitors []K, wins [][]float64, totals []float64) error {
	for i, competitor := range competitors {
		losses := 0.0
		for j := range wins {
			losses += wins[j][i]
		}

		switch {
		case totals[i] == 0:
			return errorcontext.Of(ErrNoFiniteEstimate,
				"competitor %v never wins, but every competitor needs at least one win and one loss", competitor)
		case losses == 0:
			return errorcontext.Of(ErrNoFiniteEstimate,
				"competitor %v never loses, but every competitor needs at least one win and one loss", competitor)
		}
	}

	return nil
}

// LogLikelihood returns the Bradley-Terry log-likelihood of skills on data.
// Every competitor of the dataset must have a skill; the error wraps ErrMissingSkill.
func LogLikelihood[K comparable](skills map[K]Skill, data *Dataset[K]) (float64, error) {
	competitors, wins, _, err := prepared(data)
	if err != nil {
		return 0, err
	}

	ordered, err := fit.InOrder(competitors, skills, ErrMissingSkill)
	if err != nil {
		return 0, err
	}

	total := 0.0

	for i := range competitors {
		for j := range competitors {
			if wins[i][j] > 0 {
				total += wins[i][j] * math.Log(WinProbability(ordered[i], ordered[j]))
			}
		}
	}

	return total, nil
}

// prepared validates data and returns competitors, win counts and totals.
func prepared[K comparable](data *Dataset[K]) ([]K, [][]float64, []float64, error) {
	switch {
	case data == nil:
		return nil, nil, nil, errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset is nil, so there is nothing to estimate; "+
				"record at least one comparison with Add first")
	case data.games == 0:
		return nil, nil, nil, errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset holds 0 competitors and 0 comparisons, "+
				"so there is nothing to estimate; record at least one comparison with Add first")
	case !data.connected():
		return nil, nil, nil, errorcontext.Of(ErrDisconnected,
			"the comparison graph over %d competitors and %d comparisons is not connected, "+
				"so the abilities cannot all be estimated; record comparisons that connect "+
				"every competitor to the others",
			len(data.roster.Competitors()), data.games)
	}

	wins, totals := data.winMatrix()

	return data.roster.Competitors(), wins, totals, nil
}

// winMatrix spreads the counted wins over the first-seen competitor order.
func (d *Dataset[K]) winMatrix() ([][]float64, []float64) {
	competitors := d.roster.Competitors()
	position := fit.Positions(competitors)

	wins := make([][]float64, len(competitors))

	totals := make([]float64, len(competitors))
	for i, winner := range competitors {
		wins[i] = make([]float64, len(competitors))
		for loser, count := range d.counts[winner] {
			wins[i][position[loser]] = float64(count)
			totals[i] += float64(count)
		}
	}

	return wins, totals
}

// connected reports whether the undirected comparison graph spans every competitor.
func (d *Dataset[K]) connected() bool {
	competitors := d.roster.Competitors()
	opponents := make(map[K][]K, len(competitors))

	for winner, row := range d.counts {
		for loser := range row {
			opponents[winner] = append(opponents[winner], loser)
			opponents[loser] = append(opponents[loser], winner)
		}
	}

	reached := map[K]bool{competitors[0]: true}
	for frontier, head := []K{competitors[0]}, 0; head < len(frontier); head++ {
		for _, neighbour := range opponents[frontier[head]] {
			if !reached[neighbour] {
				reached[neighbour] = true
				frontier = append(frontier, neighbour)
			}
		}
	}

	return len(reached) == len(competitors)
}

// step performs one MM update in place and returns the largest relative change.
func step(wins [][]float64, totals []float64, worths []float64) float64 {
	updated := make([]float64, len(worths))
	for i := range worths {
		denominator := 0.0
		for j := range worths {
			denominator += (wins[i][j] + wins[j][i]) / (worths[i] + worths[j])
		}

		updated[i] = totals[i] / denominator
	}

	return fit.Settle(updated, worths)
}
