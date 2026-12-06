// This file holds the fit of the Plackett-Luce model: Hunter's minorization-maximization iteration over the recorded rankings, and the log-likelihood of a set of abilities.

package plackettluce

import (
	"fmt"
	"math"
	"slices"
)

const (
	startWorth           = 1.0   // worth every competitor starts the iteration at
	defaultTolerance     = 1e-10 // largest relative worth change still called converged
	defaultMaxIterations = 1000  // MM updates a fit runs at most
)

// fitter holds the settings one Fit call runs with.
type fitter struct {
	tolerance     float64 // largest relative worth change still called converged
	maxIterations int     // MM updates the iteration runs at most
}

// Option changes one setting of a Fit call.
type Option func(*fitter) error

// Tolerance returns an Option that sets the convergence tolerance.
func Tolerance(tol float64) Option {
	return func(f *fitter) error {
		f.tolerance = tol

		return nil
	}
}

// MaxIterations returns an Option that sets the update limit.
func MaxIterations(n int) Option {
	return func(f *fitter) error {
		f.maxIterations = n

		return nil
	}
}

// validate rejects settings the iteration cannot run with: the tolerance
// must be finite, positive and below one, and at least one update allowed.
func (f *fitter) validate() error {
	if math.IsInf(f.tolerance, 0) || math.IsNaN(f.tolerance) || f.tolerance <= 0 || f.tolerance >= 1 {
		return fmt.Errorf("%w: tolerance is %v", ErrInvalidOption, f.tolerance)
	}

	if f.maxIterations < 1 {
		return fmt.Errorf("%w: iteration limit is %d", ErrInvalidOption, f.maxIterations)
	}

	return nil
}

// fitterFrom returns a fitter with the default settings changed by every
// option in order, or the first error an option or the validation reports.
func fitterFrom(options []Option) (fitter, error) {
	f := fitter{tolerance: defaultTolerance, maxIterations: defaultMaxIterations}
	for _, option := range options {
		if err := option(&f); err != nil {
			return fitter{}, err
		}
	}

	if err := f.validate(); err != nil {
		return fitter{}, err
	}

	return f, nil
}

// Fit estimates the ability of every competitor on the natural-log scale of
// the worths, centred so that the abilities of all competitors sum to zero.
// A dataset without rankings, or with a competitor that no ranking places
// first or that never loses, is rejected with ErrNoRankings, ErrNeverFirst
// or ErrNoFiniteEstimate.
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error) {
	settings, err := fitterFrom(options)
	if err != nil {
		return nil, err
	}

	competitors, rankings, wins, err := prepared(data)
	if err != nil {
		return nil, err
	}

	worths, converged := settings.iterate(rankings, wins)
	if !converged {
		return nil, fmt.Errorf(
			"%w: %d updates left relative changes above %v",
			ErrNoConvergence,
			settings.maxIterations,
			settings.tolerance,
		)
	}

	logs, skills := abilities(worths), make(map[K]Skill, len(competitors))
	for i, competitor := range competitors {
		skills[competitor] = Skill{Ability: logs[i]}
	}

	return skills, nil
}

// LogLikelihood returns the Plackett-Luce log-likelihood of skills on data.
// Every competitor of the dataset must have a skill; the error wraps ErrMissingSkill.
func LogLikelihood[K comparable](skills map[K]Skill, data *Dataset[K]) (float64, error) {
	competitors, rankings, _, err := prepared(data)
	if err != nil {
		return 0, err
	}

	logs, total := make([]float64, len(competitors)), 0.0
	for i, competitor := range competitors {
		skill, known := skills[competitor]
		if !known {
			return 0, fmt.Errorf("%w: competitor %v", ErrMissingSkill, competitor)
		}

		logs[i] = skill.Ability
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
	if data == nil || len(data.rankings) == 0 {
		return nil, nil, nil, ErrNoRankings
	}

	wins := make([]float64, len(data.competitors))

	first, lost := make([]bool, len(data.competitors)), make([]bool, len(data.competitors))
	for _, ranking := range data.rankings {
		first[ranking[0]] = true
		for _, number := range ranking[1:] {
			lost[number] = true
		}

		for _, number := range ranking[:len(ranking)-1] {
			wins[number]++
		}
	}

	if err := estimable(data.competitors, first, lost); err != nil {
		return nil, nil, nil, err
	}

	return data.competitors, data.rankings, wins, nil
}

// estimable rejects with ErrNeverFirst a competitor that no ranking places
// first and with ErrNoFiniteEstimate one that never loses a ranking.
func estimable[K comparable](competitors []K, first, lost []bool) error {
	for i, wasFirst := range first {
		if !wasFirst {
			return fmt.Errorf("%w: %v", ErrNeverFirst, competitors[i])
		}
	}

	for i, everLost := range lost {
		if !everLost {
			return fmt.Errorf("%w: competitor %v", ErrNoFiniteEstimate, competitors[i])
		}
	}

	return nil
}

// iterate runs the MM updates until the worths settle or the limit is reached.
func (f *fitter) iterate(rankings [][]int, wins []float64) ([]float64, bool) {
	worths := make([]float64, len(wins))
	for i := range worths {
		worths[i] = startWorth
	}

	for range f.maxIterations {
		if step(rankings, wins, worths) <= f.tolerance {
			return worths, true
		}
	}

	return worths, false
}

// step performs one MM update in place, Hunter's equation (30), and returns
// the largest relative change: an item's new worth is its wins over the
// summed reciprocals of the total worth of every contest it takes part in.
func step(rankings [][]int, wins, worths []float64) float64 {
	updated, change := make([]float64, len(worths)), 0.0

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

	for i, worth := range worths {
		updated[i] = wins[i] / updated[i]
		change = math.Max(change, math.Abs(updated[i]-worth)/worth)
	}

	copy(worths, updated)

	return change
}

// abilities converts worths to abilities: natural logarithms shifted to sum to zero.
func abilities(worths []float64) []float64 {
	logs, total := make([]float64, len(worths)), 0.0
	for i, worth := range worths {
		logs[i] = math.Log(worth)
		total += logs[i]
	}

	shift := total / float64(len(logs))
	for i := range logs {
		logs[i] -= shift
	}

	return logs
}

// addLogs returns the logarithm of exp(x) plus exp(y).
func addLogs(x, y float64) float64 {
	if x < y {
		x, y = y, x
	}

	return x + math.Log1p(math.Exp(y-x))
}
