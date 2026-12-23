// Package davidson implements Davidson's extension of the Bradley-Terry
// model to tied comparisons (Davidson 1970; Davidson and Beaver 1977),
// fitted with the Davidson-Beaver fixed-point iteration and a safeguard
// that never lets the likelihood fall.
package davidson

import (
	"math"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
	"github.com/larsartmann/go-rating/internal/mathx"
)

var (
	// ErrInvalidOption is returned when an option or tie parameter is unusable, or an option is nil.
	ErrInvalidOption error = errorfamily.NewRejection("davidson.invalid_option", "invalid option")
	// ErrSelfComparison is returned by Add and AddTie when both competitors are the same.
	ErrSelfComparison error = errorfamily.NewRejection(
		"davidson.self_comparison",
		"a competitor was compared with itself",
	)
	// ErrInvalidKey is returned when a competitor does not compare equal to itself, such as a NaN float.
	ErrInvalidKey error = errorfamily.NewRejection(
		"davidson.invalid_key",
		"a competitor does not compare equal to itself",
	)
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames error = errorfamily.NewRejection("davidson.no_games", "the dataset holds no games")
	// ErrDisconnected is returned when the comparison graph is not connected.
	ErrDisconnected error = errorfamily.NewRejection(
		"davidson.disconnected",
		"the comparison graph is not connected",
	)
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill error = errorfamily.NewRejection(
		"davidson.missing_skill",
		"a competitor of the dataset has no skill",
	)
	// ErrNoFiniteEstimate is returned when a competitor never wins or never loses.
	ErrNoFiniteEstimate error = errorfamily.NewRejection(
		"davidson.no_finite_estimate",
		"a competitor that never wins or never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence error = errorfamily.NewRejection("davidson.no_convergence", "the fit did not converge")
)

// Dataset counts decided games and tied games between pairs of competitors.
type Dataset[K comparable] struct {
	counts   map[K]map[K]int // wins of the key competitor over each loser
	ties     map[K]map[K]int // ties of each pair, recorded in both directions
	roster   fit.Roster[K]
	games    int
	tieCount int
}

// NewDataset returns an empty Dataset ready to record games. The zero value
// of Dataset is ready as well; only the nil pointer panics, on the first Add.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		counts:   make(map[K]map[K]int),
		ties:     make(map[K]map[K]int),
		roster:   fit.Roster[K]{},
		games:    0,
		tieCount: 0,
	}
}

// Add records one game that winner won over loser. When winner and loser are
// the same competitor, it returns an error wrapping ErrSelfComparison and
// records nothing; when one of them does not compare equal to itself, such
// as a NaN float, it returns an error wrapping ErrInvalidKey and records
// nothing too; any other game is recorded and it returns nil.
func (d *Dataset[K]) Add(winner, loser K) error {
	if winner == loser {
		return errorcontext.Of(
			ErrSelfComparison,
			"%v plays against themselves, but a game needs two competitors",
			winner,
		)
	}

	if err := checkKeys(winner, loser, "the winner", "the loser"); err != nil {
		return err
	}

	d.firstSeen(winner)
	d.firstSeen(loser)
	d.counts[winner][loser]++
	d.games++

	return nil
}

// AddTie records one game that a and b tied. When a and b are the same
// competitor, it returns an error wrapping ErrSelfComparison and records
// nothing; when one of them does not compare equal to itself, such as a NaN
// float, it returns an error wrapping ErrInvalidKey and records nothing too;
// any other game is recorded and it returns nil.
func (d *Dataset[K]) AddTie(a, b K) error {
	if a == b {
		return errorcontext.Of(ErrSelfComparison, "%v ties with themselves, but a game needs two competitors", a)
	}

	if err := checkKeys(
		a, b,
		"the first competitor of a tie",
		"the second competitor of a tie",
	); err != nil {
		return err
	}

	d.firstSeen(a)
	d.firstSeen(b)
	d.ties[a][b]++
	d.ties[b][a]++
	d.games, d.tieCount = d.games+1, d.tieCount+1

	return nil
}

// checkKeys rejects first and second when either does not compare equal to
// itself, such as a NaN float, before any map is written: the key never
// finds its rows again, so its games would be lost and no fit could find its
// skill. The two roles name the keys in the error, as "the winner" or "the
// first competitor of a tie"; first is checked before second.
func checkKeys[K comparable](first, second K, role, secondRole string) error {
	if !fit.SelfEqual(first) {
		return errorcontext.Of(ErrInvalidKey,
			"%s %v does not compare equal to itself, so the dataset can never find it again", role, first)
	}

	if !fit.SelfEqual(second) {
		return errorcontext.Of(ErrInvalidKey,
			"%s %v does not compare equal to itself, so the dataset can never find it again", secondRole, second)
	}

	return nil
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
		d.roster.Number(competitor)
	}
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	return slices.Clone(d.roster.Competitors())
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
	Skills map[K]Skill `json:"skills"`
	Tie    float64     `json:"tie"`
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
	return mathx.Elo(s.Ability)
}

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

// Fit estimates a worth per competitor and one tie parameter, returning the
// logarithms of the worths centred so that all abilities sum to zero. A
// competitor that has neither a win nor a tie, or neither a loss nor a tie,
// is rejected with ErrNoFiniteEstimate before the iteration starts. A nil
// option, or a setting out of range, is an error wrapping ErrInvalidOption.
func Fit[K comparable](data *Dataset[K], options ...Option) (Result[K], error) {
	settings, err := fit.Configure(options, ErrInvalidOption)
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

	roots, tie, converged := comparisons.iterate(settings)
	if !converged {
		return Result[K]{}, settings.NoConvergence(ErrNoConvergence)
	}

	return comparisons.result(roots, tie), nil
}

// LogLikelihood returns the Davidson log-likelihood of a fitted model on
// data. The tie parameter may be zero but not negative or non-finite. Every
// competitor of the dataset must have a skill; the error wraps ErrMissingSkill.
func LogLikelihood[K comparable](result Result[K], data *Dataset[K]) (float64, error) {
	if result.Tie < 0 || !mathx.Finite(result.Tie) {
		return 0, errorcontext.Of(
			ErrInvalidOption,
			"tie parameter is %v, it must be finite and not negative",
			result.Tie,
		)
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
