// This file holds the fit of the Bradley-Terry model: Hunter's minorization-maximization iteration over the counted comparisons of a dataset, and the log-likelihood of a set of abilities.

package bradleyterry

import (
	"fmt"
	"math"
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

// Fit estimates the ability of every competitor on the natural-log scale of
// the worths, centred so that the abilities of all competitors sum to zero.
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error) {
	f, err := newFitter(options)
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

	worths, converged := f.iterate(wins, totals)
	if !converged {
		return nil, fmt.Errorf(
			"%w: %d updates left relative changes above %v",
			ErrNoConvergence,
			f.maxIterations,
			f.tolerance,
		)
	}

	return skillsFrom(competitors, abilities(worths)), nil
}

// newFitter builds a fitter from the default settings and the options, then
// validates it.
func newFitter(options []Option) (*fitter, error) {
	f := fitter{tolerance: defaultTolerance, maxIterations: defaultMaxIterations}
	for _, option := range options {
		if err := option(&f); err != nil {
			return nil, err
		}
	}

	if err := f.validate(); err != nil {
		return nil, err
	}

	return &f, nil
}

// skillsFrom maps every competitor to the skill of its ability.
func skillsFrom[K comparable](competitors []K, abilities []float64) map[K]Skill {
	skills := make(map[K]Skill, len(competitors))
	for i, competitor := range competitors {
		skills[competitor] = Skill{Ability: abilities[i]}
	}

	return skills
}

// noMissingOutcomes enforces Ford's condition: every competitor needs a win and a loss.
func noMissingOutcomes[K comparable](competitors []K, wins [][]float64, totals []float64) error {
	for i, competitor := range competitors {
		losses := 0.0
		for j := range wins {
			losses += wins[j][i]
		}

		if totals[i] == 0 || losses == 0 {
			return fmt.Errorf("%w: competitor %v", ErrNoFiniteEstimate, competitor)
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

	for _, competitor := range competitors {
		if _, ok := skills[competitor]; !ok {
			return 0, fmt.Errorf("%w: competitor %v", ErrMissingSkill, competitor)
		}
	}

	total := 0.0

	for i, winner := range competitors {
		for j, loser := range competitors {
			if wins[i][j] > 0 {
				total += wins[i][j] * math.Log(WinProbability(skills[winner], skills[loser]))
			}
		}
	}

	return total, nil
}

// prepared validates data and returns competitors, win counts and totals.
func prepared[K comparable](data *Dataset[K]) ([]K, [][]float64, []float64, error) {
	switch {
	case data == nil || data.games == 0:
		return nil, nil, nil, ErrNoGames
	case data.broken:
		return nil, nil, nil, ErrSelfComparison
	case !data.connected():
		return nil, nil, nil, ErrDisconnected
	}

	wins, totals := data.winMatrix()

	return data.competitors, wins, totals, nil
}

// winMatrix spreads the counted wins over the first-seen competitor order.
func (d *Dataset[K]) winMatrix() ([][]float64, []float64) {
	position := make(map[K]int, len(d.competitors))
	for i, competitor := range d.competitors {
		position[competitor] = i
	}

	wins := make([][]float64, len(d.competitors))

	totals := make([]float64, len(d.competitors))
	for i, winner := range d.competitors {
		wins[i] = make([]float64, len(d.competitors))
		for loser, count := range d.counts[winner] {
			wins[i][position[loser]] = float64(count)
			totals[i] += float64(count)
		}
	}

	return wins, totals
}

// connected reports whether the undirected comparison graph spans every competitor.
func (d *Dataset[K]) connected() bool {
	opponents := make(map[K][]K, len(d.competitors))
	for winner, row := range d.counts {
		for loser := range row {
			opponents[winner] = append(opponents[winner], loser)
			opponents[loser] = append(opponents[loser], winner)
		}
	}

	reached := map[K]bool{d.competitors[0]: true}
	for frontier, head := []K{d.competitors[0]}, 0; head < len(frontier); head++ {
		for _, neighbour := range opponents[frontier[head]] {
			if !reached[neighbour] {
				reached[neighbour] = true
				frontier = append(frontier, neighbour)
			}
		}
	}

	return len(reached) == len(d.competitors)
}

// iterate runs the MM updates until the worths settle or the limit is reached.
func (f *fitter) iterate(wins [][]float64, totals []float64) ([]float64, bool) {
	worths := make([]float64, len(totals))
	for i := range worths {
		worths[i] = startWorth
	}

	for range f.maxIterations {
		if step(wins, totals, worths) <= f.tolerance {
			return worths, true
		}
	}

	return worths, false
}

// step performs one MM update in place and returns the largest relative change.
func step(wins [][]float64, totals []float64, worths []float64) float64 {
	updated, change := make([]float64, len(worths)), 0.0
	for i := range worths {
		denominator := 0.0
		for j := range worths {
			denominator += (wins[i][j] + wins[j][i]) / (worths[i] + worths[j])
		}

		updated[i] = totals[i] / denominator
		change = math.Max(change, math.Abs(updated[i]-worths[i])/worths[i])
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

	shift := total / float64(len(worths))
	for i := range logs {
		logs[i] -= shift
	}

	return logs
}
