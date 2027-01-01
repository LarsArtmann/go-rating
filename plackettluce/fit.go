// This file holds the fit of the Plackett-Luce model: Hunter's minorization-maximization iteration over the recorded rankings, and the log-likelihood of a set of abilities.

package plackettluce

import (
	"math"
	"slices"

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
// A dataset without rankings, or with a competitor that no ranking places
// first or that never loses, is rejected with ErrNoRankings, ErrNeverFirst
// or ErrNoFiniteEstimate.
// A nil option, like an unusable one, is an error wrapping ErrInvalidOption.
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error) {
	settings, err := fit.Configure(options, ErrInvalidOption)
	if err != nil {
		return nil, err
	}

	competitors, rankings, wins, err := prepared(data)
	if err != nil {
		return nil, err
	}

	worths, converged := settings.Iterate(len(wins), func(worths []float64) float64 {
		return step(rankings, wins, worths)
	})
	if !converged {
		return nil, settings.NoConvergence(ErrNoConvergence)
	}

	return fit.By(competitors, fit.Abilities(worths), ability), nil
}

// LogLikelihood returns the Plackett-Luce log-likelihood of skills on data.
// Every competitor of the dataset must have a skill; the error wraps ErrMissingSkill.
func LogLikelihood[K comparable](skills map[K]Skill, data *Dataset[K]) (float64, error) {
	competitors, rankings, _, err := prepared(data)
	if err != nil {
		return 0, err
	}

	ordered, err := fit.InOrder(competitors, skills, ErrMissingSkill)
	if err != nil {
		return 0, err
	}

	logs, total := make([]float64, len(competitors)), 0.0
	for i := range competitors {
		logs[i] = ordered[i].Ability
	}

	for _, ranking := range rankings {
		below := math.Inf(-1) // log of the worths ranked below the position
		for _, r := range slices.Backward(ranking) {
			total += logs[r] - addLogs(logs[r], below)
			below = addLogs(logs[r], below)
		}
	}

	return total, nil
}

// prepared validates data and returns its competitors, rankings and wins;
// wins counts per competitor the contests it won.
func prepared[K comparable](data *Dataset[K]) ([]K, [][]int, []float64, error) {
	if err := rejectNoRankings(data); err != nil {
		return nil, nil, nil, err
	}

	competitors := data.roster.Competitors()

	wins := make([]float64, len(competitors))

	first, lost := make([]bool, len(competitors)), make([]bool, len(competitors))
	for _, ranking := range data.rankings {
		first[ranking[0]] = true
		for _, number := range ranking[1:] {
			lost[number] = true
		}

		for _, number := range ranking[:len(ranking)-1] {
			wins[number]++
		}
	}

	if err := estimable(competitors, first, lost); err != nil {
		return nil, nil, nil, err
	}

	return competitors, data.rankings, wins, nil
}

// rejectNoRankings returns the rejection of a dataset without rankings, a
// nil one or an empty one, and nil when the dataset holds a ranking.
func rejectNoRankings[K comparable](data *Dataset[K]) error {
	switch {
	case data == nil:
		return errorcontext.Of(ErrNoRankings,
			"no games to fit: the dataset is nil, so there is nothing to estimate; "+
				"record at least one ranking with AddRanking first")
	case len(data.rankings) == 0:
		return errorcontext.Of(ErrNoRankings,
			"no games to fit: the dataset holds 0 competitors and 0 rankings, "+
				"so there is nothing to estimate; record at least one ranking with AddRanking first")
	}

	return nil
}

// estimable rejects with ErrNeverFirst a competitor that no ranking places
// first and with ErrNoFiniteEstimate one that never loses a ranking.
func estimable[K comparable](competitors []K, first, lost []bool) error {
	for i, wasFirst := range first {
		if !wasFirst {
			return errorcontext.Of(ErrNeverFirst,
				"competitor %v is never first in a ranking, but every competitor needs to be first in one",
				competitors[i])
		}
	}

	for i, everLost := range lost {
		if !everLost {
			return errorcontext.Of(
				ErrNoFiniteEstimate,
				"competitor %v is never ranked below first, but every competitor needs to be below first in one ranking",
				competitors[i],
			)
		}
	}

	return nil
}

// step performs one MM update in place, Hunter's equation (30), and returns
// the largest relative change: an item's new worth is its wins over the
// summed reciprocals of the total worth of every contest it takes part in.
func step(rankings [][]int, wins, worths []float64) float64 {
	updated := make([]float64, len(worths))

	for _, ranking := range rankings {
		total, above, shared := 0.0, 0.0, 0.0
		for _, number := range ranking {
			total += worths[number]
		}

		for position, number := range ranking {
			if position < len(ranking)-1 { // the last item wins no contest
				shared += 1 / (total - above)
			}

			updated[number] += shared
			above += worths[number]
		}
	}

	for i := range worths {
		updated[i] = wins[i] / updated[i]
	}

	return fit.Settle(updated, worths)
}

// addLogs returns the logarithm of exp(x) plus exp(y).
func addLogs(x, y float64) float64 {
	if x < y {
		x, y = y, x
	}

	return x + math.Log1p(math.Exp(y-x))
}
