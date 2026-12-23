// Package bradleyterry implements the Bradley-Terry model (Bradley and
// Terry 1952) fitted with Hunter's minorization-maximization algorithm
// (Hunter 2004, section 2): from counted pairwise comparisons it estimates
// worths whose ratios are the odds of one competitor beating another.
package bradleyterry

import (
	"math"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
	"github.com/larsartmann/go-rating/internal/mathx"
)

var (
	// ErrInvalidOption is returned when an option sets an unusable value or is nil.
	ErrInvalidOption error = errorfamily.NewRejection("bradleyterry.invalid_option", "invalid option")
	// ErrSelfComparison is returned by Add when winner and loser are the same competitor.
	ErrSelfComparison error = errorfamily.NewRejection(
		"bradleyterry.self_comparison",
		"a competitor was compared with itself",
	)
	// ErrInvalidKey is returned when a competitor does not compare equal to itself, such as a NaN float.
	ErrInvalidKey error = errorfamily.NewRejection(
		"bradleyterry.invalid_key",
		"a competitor does not compare equal to itself",
	)
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames error = errorfamily.NewRejection("bradleyterry.no_games", "the dataset holds no games")
	// ErrDisconnected is returned when the comparison graph is not connected.
	ErrDisconnected error = errorfamily.NewRejection(
		"bradleyterry.disconnected",
		"the comparison graph is not connected",
	)
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill error = errorfamily.NewRejection(
		"bradleyterry.missing_skill",
		"a competitor of the dataset has no skill",
	)
	// ErrNoFiniteEstimate is returned when a competitor never wins or never loses.
	ErrNoFiniteEstimate error = errorfamily.NewRejection(
		"bradleyterry.no_finite_estimate",
		"a competitor that never wins or never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence error = errorfamily.NewRejection("bradleyterry.no_convergence", "the fit did not converge")
)

// Dataset counts the pairwise comparisons behind a fit.
type Dataset[K comparable] struct {
	counts map[K]map[K]int // wins of the key competitor over each loser; one row per competitor ever seen
	roster fit.Roster[K]   // competitors in first-seen order, each with its position
	games  int             // comparisons recorded so far
}

// NewDataset returns an empty Dataset ready to record comparisons. The zero
// value is ready too; the nil pointer is not: recording on it panics.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		counts: make(map[K]map[K]int),
		roster: fit.Roster[K]{},
		games:  0,
	}
}

// Add records one comparison that winner won over loser and returns nil. When
// winner and loser are the same competitor, Add records nothing and returns
// an error that wraps ErrSelfComparison. A winner or a loser that does not
// compare equal to itself, such as a NaN float, records nothing as well and
// returns an error that wraps ErrInvalidKey.
func (d *Dataset[K]) Add(winner, loser K) error {
	if winner == loser {
		return errorcontext.Of(ErrSelfComparison,
			"%v is compared with themselves, but a comparison needs two competitors", winner)
	}

	if err := checkKeys(winner, loser); err != nil {
		return err
	}

	d.firstSeen(winner)
	d.firstSeen(loser)
	d.counts[winner][loser]++
	d.games++

	return nil
}

// checkKeys rejects a winner or a loser that does not compare equal to
// itself, such as a NaN float, before any map is written: the key never
// finds its entry again, so its counts would be lost and no fit could find
// its skill. The winner is checked first.
func checkKeys[K comparable](winner, loser K) error {
	if !fit.SelfEqual(winner) {
		return errorcontext.Of(ErrInvalidKey,
			"the winner %v does not compare equal to itself, so the dataset can never find it again", winner)
	}

	if !fit.SelfEqual(loser) {
		return errorcontext.Of(ErrInvalidKey,
			"the loser %v does not compare equal to itself, so the dataset can never find it again", loser)
	}

	return nil
}

// firstSeen gives a competitor an empty count row and its position in the
// roster the first time it turns up.
func (d *Dataset[K]) firstSeen(competitor K) {
	if d.counts == nil { // a zero-value Dataset records its first game, too
		d.counts = make(map[K]map[K]int)
	}

	if d.counts[competitor] == nil {
		d.counts[competitor] = make(map[K]int)
		d.roster.Number(competitor)
	}
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	return slices.Clone(d.roster.Competitors())
}

// Games returns the number of comparisons recorded.
func (d *Dataset[K]) Games() int {
	return d.games
}

// Skill is one competitor's Bradley-Terry strength: Ability is the natural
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
	return mathx.Elo(s.Ability)
}
