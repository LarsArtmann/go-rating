// Package plackettluce implements the Plackett-Luce model (Luce 1959,
// Plackett 1975) for full and partial rankings, fitted with Hunter's
// minorization-maximization algorithm (Hunter 2004, section 5): the chance
// of a ranking is the product over its positions of the worth of the item
// there over the summed worths of it and everything ranked below it.
package plackettluce

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

const (
	startWorth           = 1.0       // worth every competitor starts the iteration at
	defaultTolerance     = 1e-10     // largest relative worth change still called converged
	defaultMaxIterations = 1000      // MM updates a fit runs at most
	minRankingLength     = 2         // fewest competitors a ranking orders
	eloOrigin            = 1500.0    // Elo rating of an ability of zero
	eloSpan              = 400.0     // Elo difference worth a tenfold ratio of worths
	eloBaseLog           = math.Ln10 // natural logarithm of the base of the Elo scale
)

var (
	// ErrInvalidOption is returned when an option sets an unusable value.
	ErrInvalidOption = errors.New("plackettluce: invalid option")
	// ErrInvalidRanking is returned when a ranking is too short or repeats a competitor.
	ErrInvalidRanking = errors.New("plackettluce: a ranking needs at least two distinct competitors")
	// ErrNoRankings is returned when the dataset holds no rankings.
	ErrNoRankings = errors.New("plackettluce: the dataset holds no rankings")
	// ErrNeverFirst is returned when no ranking places a competitor first.
	ErrNeverFirst = errors.New(
		"plackettluce: a competitor is never ranked first, so its ability has no finite estimate",
	)
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill = errors.New("plackettluce: a competitor of the dataset has no skill")
	// ErrNoFiniteEstimate is returned when a competitor never loses a ranking.
	ErrNoFiniteEstimate = errors.New(
		"plackettluce: a competitor that never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence = errors.New("plackettluce: the fit did not converge")
)

// Dataset holds the rankings behind a fit.
type Dataset[K comparable] struct {
	competitors []K       // competitors in first-seen order
	numbers     map[K]int // position of each competitor in competitors
	rankings    [][]int   // each ranking as competitor numbers, best first
}

// NewDataset returns an empty Dataset ready to record rankings.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{numbers: make(map[K]int)}
}

// AddRanking records one ranking from best to worst, of all competitors or
// only some. A ranking with fewer than two competitors or a repeated one is
// rejected with an error wrapping ErrInvalidRanking and changes nothing.
func (d *Dataset[K]) AddRanking(order []K) error {
	if err := checkRanking(order); err != nil {
		return err
	}

	if d.numbers == nil { // a zero-value Dataset records its first ranking, too
		d.numbers = make(map[K]int)
	}

	ranking := make([]int, len(order))
	for i, competitor := range order {
		if _, seen := d.numbers[competitor]; !seen {
			d.numbers[competitor] = len(d.competitors)
			d.competitors = append(d.competitors, competitor)
		}

		ranking[i] = d.numbers[competitor]
	}

	d.rankings = append(d.rankings, ranking)

	return nil
}

// checkRanking rejects a ranking with fewer than two competitors or a repeated one.
func checkRanking[K comparable](order []K) error {
	if len(order) < minRankingLength {
		return fmt.Errorf("%w: got %d competitors", ErrInvalidRanking, len(order))
	}

	seen := make(map[K]bool, len(order))
	for _, competitor := range order {
		if seen[competitor] {
			return fmt.Errorf("%w: %v twice", ErrInvalidRanking, competitor)
		}

		seen[competitor] = true
	}

	return nil
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	competitors := make([]K, len(d.competitors))
	copy(competitors, d.competitors)

	return competitors
}

// Rankings returns the number of rankings recorded.
func (d *Dataset[K]) Rankings() int {
	return len(d.rankings)
}

// Skill is one competitor's Plackett-Luce strength: Ability is the natural
// logarithm of the competitor's worth.
type Skill struct {
	Ability float64 `json:"ability"`
}

// Score returns the ability.
func (s Skill) Score() float64 {
	return s.Ability
}

// WinProbability returns the chance that winner beats loser.
func WinProbability(winner, loser Skill) float64 {
	return 1 / (1 + math.Exp(loser.Ability-winner.Ability))
}

// Elo converts an ability to the Elo scale.
func Elo(s Skill) float64 {
	return eloOrigin + s.Ability*eloSpan/eloBaseLog
}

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
// A dataset without rankings, or with a competitor that no ranking places
// first or that never loses, is rejected with ErrNoRankings, ErrNeverFirst
// or ErrNoFiniteEstimate.
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error) {
	f := fitter{tolerance: defaultTolerance, maxIterations: defaultMaxIterations}
	for _, option := range options {
		if err := option(&f); err != nil {
			return nil, err
		}
	}

	if err := f.validate(); err != nil {
		return nil, err
	}

	competitors, rankings, wins, err := prepared(data)
	if err != nil {
		return nil, err
	}

	worths, converged := f.iterate(rankings, wins)
	if !converged {
		return nil, fmt.Errorf(
			"%w: %d updates left relative changes above %v",
			ErrNoConvergence,
			f.maxIterations,
			f.tolerance,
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

	for i, wasFirst := range first {
		if !wasFirst {
			return nil, nil, nil, fmt.Errorf("%w: %v", ErrNeverFirst, data.competitors[i])
		}
	}

	for i, everLost := range lost {
		if !everLost {
			return nil, nil, nil, fmt.Errorf("%w: competitor %v", ErrNoFiniteEstimate, data.competitors[i])
		}
	}

	return data.competitors, data.rankings, wins, nil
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
