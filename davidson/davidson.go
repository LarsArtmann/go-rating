// Package davidson implements Davidson's extension of the Bradley-Terry
// model to tied comparisons (Davidson 1970; Davidson and Beaver 1977),
// fitted with the Davidson-Beaver fixed-point iteration and a safeguard
// that never lets the likelihood fall.
package davidson

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

const (
	eloOrigin  = 1500.0    // Elo rating of an ability of zero
	eloSpan    = 400.0     // Elo difference worth a tenfold ratio of worths
	eloBaseLog = math.Ln10 // natural logarithm of the base of the Elo scale
)

var (
	// ErrInvalidOption is returned when an option or tie parameter is unusable.
	ErrInvalidOption = errors.New("davidson: invalid option")
	// ErrSelfComparison is returned when a competitor was compared with itself.
	ErrSelfComparison = errors.New("davidson: a competitor was compared with itself")
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames = errors.New("davidson: the dataset holds no games")
	// ErrDisconnected is returned when the comparison graph is not connected.
	ErrDisconnected = errors.New("davidson: the comparison graph is not connected")
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill = errors.New("davidson: a competitor of the dataset has no skill")
	// ErrNoFiniteEstimate is returned when a competitor never wins or never loses.
	ErrNoFiniteEstimate = errors.New(
		"davidson: a competitor that never wins or never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence = errors.New("davidson: the fit did not converge")
)

// Dataset counts decided games and tied games between pairs of competitors.
type Dataset[K comparable] struct {
	counts      map[K]map[K]int // wins of the key competitor over each loser
	ties        map[K]map[K]int // ties of each pair, recorded in both directions
	competitors []K
	games       int
	tieCount    int
	broken      bool // a competitor was compared with itself
}

// NewDataset returns an empty Dataset ready to record games.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		counts:      make(map[K]map[K]int),
		ties:        make(map[K]map[K]int),
		competitors: nil,
		games:       0,
		tieCount:    0,
		broken:      false,
	}
}

// Add records one game that winner won over loser; a competitor compared
// with itself is counted but flagged for Fit to reject.
func (d *Dataset[K]) Add(winner, loser K) {
	d.firstSeen(winner)
	d.firstSeen(loser)
	d.broken = d.broken || winner == loser
	d.counts[winner][loser]++
	d.games++
}

// AddTie records one game that a and b tied; a competitor compared with
// itself is counted but flagged for Fit to reject.
func (d *Dataset[K]) AddTie(a, b K) {
	d.firstSeen(a)
	d.firstSeen(b)
	d.broken = d.broken || a == b
	d.ties[a][b]++
	d.ties[b][a]++
	d.games, d.tieCount = d.games+1, d.tieCount+1
}

// firstSeen gives a competitor empty count and tie rows the first time it
// turns up.
func (d *Dataset[K]) firstSeen(competitor K) {
	if d.counts == nil { // a zero-value Dataset records its first game, too
		d.counts, d.ties = make(map[K]map[K]int), make(map[K]map[K]int)
	}

	if d.counts[competitor] == nil {
		d.counts[competitor] = make(map[K]int)
		d.ties[competitor] = make(map[K]int)
		d.competitors = append(d.competitors, competitor)
	}
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	return slices.Clone(d.competitors)
}

// Games returns the number of games recorded, ties included.
func (d *Dataset[K]) Games() int {
	return d.games
}

// Skill is one competitor's Davidson strength: the natural logarithm of a
// worth.
type Skill struct {
	Ability float64 `json:"ability"`
}

// Score returns the ability.
func (s Skill) Score() float64 {
	return s.Ability
}

// Result is a fitted Davidson model: every competitor's ability and the tie
// parameter.
type Result[K comparable] struct {
	Skills map[K]Skill
	Tie    float64
}

// WinProbability returns the chance that winner beats loser at the tie
// parameter.
func WinProbability(winner, loser Skill, tie float64) float64 {
	worthWinner, worthLoser := math.Exp(winner.Ability), math.Exp(loser.Ability)

	return worthWinner / denominator(worthWinner, worthLoser, tie)
}

// TieProbability returns the chance that a and b tie at the tie parameter.
func TieProbability(a, b Skill, tie float64) float64 {
	worthA, worthB := math.Exp(a.Ability), math.Exp(b.Ability)

	return tie * math.Sqrt(worthA*worthB) / denominator(worthA, worthB, tie)
}

// denominator is D_ij: two worths plus the tie term between them.
func denominator(worthA, worthB, tie float64) float64 {
	return worthA + worthB + tie*math.Sqrt(worthA*worthB)
}

// Elo converts an ability to the Elo scale.
func Elo(s Skill) float64 {
	return eloOrigin + s.Ability*eloSpan/eloBaseLog
}

// fitter holds the settings one Fit call runs with.
type fitter struct {
	tolerance     float64 // largest relative change still called converged
	maxIterations int     // fixed-point updates the iteration runs at most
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

// Fit estimates a worth per competitor and one tie parameter, returning the
// logarithms of the worths centred so that all abilities sum to zero. A
// competitor that has neither a win nor a tie, or neither a loss nor a tie,
// is rejected with ErrNoFiniteEstimate before the iteration starts.
func Fit[K comparable](data *Dataset[K], options ...Option) (Result[K], error) {
	f, err := newFitter(options)
	if err != nil {
		return Result[K]{}, err
	}

	comparisons, err := prepared(data)
	if err != nil {
		return Result[K]{}, err
	}

	if err := comparisons.finiteEstimates(); err != nil {
		return Result[K]{}, err
	}

	roots, tie, converged := comparisons.iterate(f)
	if !converged {
		return Result[K]{}, fmt.Errorf(
			"%w: %d updates left relative changes above %v",
			ErrNoConvergence,
			f.maxIterations,
			f.tolerance,
		)
	}

	return comparisons.result(roots, tie), nil
}

// newFitter builds a fitter from the default settings and the options, then
// validates it.
func newFitter(options []Option) (fitter, error) {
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

// LogLikelihood returns the Davidson log-likelihood of a fitted model on
// data. The tie parameter may be zero but not negative or non-finite. Every
// competitor of the dataset must have a skill; the error wraps ErrMissingSkill.
func LogLikelihood[K comparable](result Result[K], data *Dataset[K]) (float64, error) {
	if result.Tie < 0 || math.IsNaN(result.Tie) || math.IsInf(result.Tie, 0) {
		return 0, fmt.Errorf("%w: tie parameter is %v", ErrInvalidOption, result.Tie)
	}

	comparisons, err := prepared(data)
	if err != nil {
		return 0, err
	}

	roots, err := comparisons.worthRoots(result.Skills)
	if err != nil {
		return 0, err
	}

	return comparisons.logLikelihood(roots, result.Tie), nil
}
