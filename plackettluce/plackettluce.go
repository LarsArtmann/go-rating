// Package plackettluce implements the Plackett-Luce model (Luce 1959,
// Plackett 1975) for full and partial rankings, fitted with Hunter's
// minorization-maximization algorithm (Hunter 2004, section 5): the chance
// of a ranking is the product over its positions of the worth of the item
// there over the summed worths of it and everything ranked below it.
package plackettluce

import (
	"math"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
	"github.com/larsartmann/go-rating/internal/mathx"
)

const (
	minRankingLength = 2 // fewest competitors a ranking orders
)

var (
	// ErrInvalidOption is returned when an option sets an unusable value or is nil.
	ErrInvalidOption error = errorfamily.NewRejection("plackettluce.invalid_option", "invalid option")
	// ErrInvalidRanking is returned when a ranking is too short or repeats a competitor.
	ErrInvalidRanking error = errorfamily.NewRejection(
		"plackettluce.invalid_ranking",
		"a ranking needs at least two distinct competitors",
	)
	// ErrInvalidKey is returned when a competitor does not compare equal to itself, such as a NaN float.
	ErrInvalidKey error = errorfamily.NewRejection(
		"plackettluce.invalid_key",
		"a competitor does not compare equal to itself",
	)
	// ErrNoRankings is returned when the dataset holds no rankings.
	ErrNoRankings error = errorfamily.NewRejection("plackettluce.no_rankings", "the dataset holds no rankings")
	// ErrNeverFirst is returned when no ranking places a competitor first.
	ErrNeverFirst error = errorfamily.NewRejection(
		"plackettluce.never_first",
		"a competitor is never ranked first, so its ability has no finite estimate",
	)
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill error = errorfamily.NewRejection(
		"plackettluce.missing_skill",
		"a competitor of the dataset has no skill",
	)
	// ErrNoFiniteEstimate is returned when a competitor never loses a ranking.
	ErrNoFiniteEstimate error = errorfamily.NewRejection(
		"plackettluce.no_finite_estimate",
		"a competitor that never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence error = errorfamily.NewRejection("plackettluce.no_convergence", "the fit did not converge")
)

// Dataset holds the rankings behind a fit.
type Dataset[K comparable] struct {
	roster   fit.Roster[K] // competitors in first-seen order, with the position of each
	rankings [][]int       // each ranking as competitor numbers, best first
}

// NewDataset returns an empty Dataset ready to record rankings. The zero
// value of Dataset is ready as well; only the nil pointer panics, on the
// first AddRanking.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		roster:   fit.Roster[K]{},
		rankings: nil,
	}
}

// AddRanking records one ranking from best to worst, of all competitors or
// only some. A ranking with fewer than two competitors or a repeated one is
// rejected with an error wrapping ErrInvalidRanking and changes nothing. A
// competitor that does not compare equal to itself, such as a NaN float, is
// rejected with an error wrapping ErrInvalidKey and changes nothing too.
func (d *Dataset[K]) AddRanking(order []K) error {
	if err := checkRanking(order); err != nil {
		return err
	}

	ranking := make([]int, len(order))
	for i, competitor := range order {
		ranking[i] = d.roster.Number(competitor)
	}

	d.rankings = append(d.rankings, ranking)

	return nil
}

// checkRanking rejects a ranking with fewer than two competitors or a repeated
// one, then a competitor that does not compare equal to itself, checked in
// that order: a NaN never counts as repeated, because it does not compare
// equal to itself either.
func checkRanking[K comparable](order []K) error {
	if len(order) < minRankingLength {
		return errorcontext.Of(ErrInvalidRanking, "the ranking has %s, it needs at least two",
			errorcontext.Count(len(order), "competitor"))
	}

	seen := make(map[K]bool, len(order))
	for _, competitor := range order {
		if seen[competitor] {
			return errorcontext.Of(ErrInvalidRanking,
				"competitor %v appears twice in the ranking, but every competitor may appear once", competitor)
		}

		seen[competitor] = true
	}

	if err := checkKeys(order); err != nil {
		return err
	}

	return nil
}

// checkKeys rejects a competitor of the ranking that does not compare equal
// to itself, such as a NaN float, before the roster numbers it: the key never
// finds its position again, so the roster would append it on every call. The
// error names the competitor's place in the ranking, counted from one.
func checkKeys[K comparable](order []K) error {
	for i, competitor := range order {
		if !fit.SelfEqual(competitor) {
			return errorcontext.Of(ErrInvalidKey,
				"competitor %d of the ranking, %v, does not compare equal to itself, "+
					"so the dataset can never find it again",
				i+1, competitor)
		}
	}

	return nil
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	return slices.Clone(d.roster.Competitors())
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
	return mathx.Elo(s.Ability)
}
