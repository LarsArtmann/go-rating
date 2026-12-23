// Package rating defines the contract every rating system in the library implements:
// a skill value, a description of how a match finished, validation of that description
// and the helpers shared by all systems. Concrete systems only supply the Skill type
// and the update rule; everything else is built on the declarations here.
//
// Every error the library returns is a coded error of go-error-family: it wraps one
// of the package's sentinel values, so errors.Is recognizes it, and its code and
// family let a caller classify it without reading the message. Data the library
// cannot use is a Rejection that changed nothing; an Orchestration error reports
// an error in the calling program or in a System.
package rating

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// Skill is a system's estimate of one competitor's strength.
type Skill interface {
	// Score is the point estimate on the system's native scale.
	Score() float64
}

// Uncertain is a Skill that also knows its standard deviation on Score's scale.
type Uncertain interface {
	Skill
	// Uncertainty is the standard deviation of the true strength around Score.
	Uncertainty() float64
}

// Outcome is the result of a match from one side's point of view.
type Outcome uint8

const (
	// Loss is a lost match.
	Loss Outcome = iota
	// Draw is a tied match.
	Draw
	// Win is a won match.
	Win
)

// Points per outcome on the usual 0, 0.5, 1 scale.
const (
	drawPoints  = 0.5
	winPoints   = 1.0
	minSides    = 2
	maxConfiden = 1.0
)

// String returns "loss", "draw" or "win".
func (o Outcome) String() string {
	switch o {
	case Loss:
		return "loss"
	case Draw:
		return "draw"
	case Win:
		return "win"
	default:
		return "outcome(" + strconv.Itoa(int(o)) + ")"
	}
}

// Points returns 1 for Win, 0.5 for Draw and 0 for Loss.
func (o Outcome) Points() float64 {
	switch o {
	case Win:
		return winPoints
	case Draw:
		return drawPoints
	case Loss:
		return 0
	default:
		return 0
	}
}

// Opposite returns the same match seen from the other side.
func (o Outcome) Opposite() Outcome {
	switch o {
	case Win:
		return Loss
	case Draw:
		return Draw
	case Loss:
		return Win
	default:
		return Draw
	}
}

// Match describes how the sides of a match finished.
type Match struct {
	// Ranks is the finishing position per side; lower is better, equal ranks tie
	// and nil means the input order is the finishing order.
	Ranks []int `json:"ranks"`
	// Weights is per side, per member; finite and non-negative; nil = everyone fully.
	Weights [][]float64 `json:"weights"`
}

// Tie returns a Match whose sides all share rank 0.
func Tie(sides int) Match {
	if sides <= 0 {
		return Match{Ranks: []int{}}
	}

	return Match{Ranks: make([]int, sides)}
}

// CheckMatch validates m for a match whose sides have the given member counts.
// A nil Ranks or Weights is valid; otherwise both must describe every side.
func CheckMatch(members []int, m Match) error {
	if len(members) < minSides {
		return errorcontext.Of(
			ErrTooFewSides,
			"the match has %s, it needs at least two",
			errorcontext.Count(len(members), "side"),
		)
	}

	if err := checkRanks(len(members), m.Ranks); err != nil {
		return err
	}

	return checkWeights(members, m.Weights)
}

func checkRanks(sides int, ranks []int) error {
	if ranks == nil {
		return nil
	}

	if len(ranks) != sides {
		return errorcontext.Of(ErrRankCount, "Ranks has %s for %s, but every side needs one",
			entries(len(ranks)), errorcontext.Count(sides, "side"))
	}

	for side, rank := range ranks {
		if rank < 0 {
			return errorcontext.Of(ErrNegativeRank, "side %d has rank %d, but a rank cannot be negative", side, rank)
		}
	}

	return nil
}

// entries names n entries for a message, one entry or many entries.
func entries(n int) string {
	return errorcontext.Plural(n, errorcontext.Noun{One: "entry", Many: "entries"})
}

func checkWeights(members []int, weights [][]float64) error {
	if weights == nil {
		return nil
	}

	if len(weights) != len(members) {
		return errorcontext.Of(ErrWeightCount, "Weights has %s for %s, but every side needs one",
			entries(len(weights)), errorcontext.Count(len(members), "side"))
	}

	for side, sideWeights := range weights {
		if err := checkSideWeights(side, members[side], sideWeights); err != nil {
			return err
		}
	}

	return nil
}

func checkSideWeights(side, want int, weights []float64) error {
	if len(weights) != want {
		return errorcontext.Of(ErrWeightCount, "side %d has %s for %s, but every member needs one",
			side, errorcontext.Count(len(weights), "weight"), errorcontext.Count(want, "member"))
	}

	for member, w := range weights {
		if w < 0 || !mathx.Finite(w) {
			return errorcontext.Of(
				ErrInvalidWeight,
				"side %d member %d has weight %v, it must be finite and non-negative",
				side,
				member,
				w,
			)
		}
	}

	return nil
}

// Conservative returns Score minus z standard deviations; the pessimistic ranking key.
func Conservative[S Uncertain](s S, z float64) float64 {
	return s.Score() - z*s.Uncertainty()
}

// Confidence is 0 for a newcomer's uncertainty and approaches 1 as uncertainty
// shrinks; the result is clamped to 0..1. The skill argument is the competitor
// whose confidence is measured.
func Confidence[S Uncertain](skill, newcomer S) float64 {
	limit := newcomer.Uncertainty()
	if limit == 0 {
		return maxConfiden
	}

	c := maxConfiden - skill.Uncertainty()/limit

	return math.Max(0, math.Min(maxConfiden, c))
}

// InputRanks returns the ranks of a match whose finishing order is its input
// order: side i has rank i. It returns nil when sides is not positive.
func InputRanks(sides int) []int {
	if sides <= 0 {
		return nil
	}

	ranks := make([]int, sides)
	for side := range ranks {
		ranks[side] = side
	}

	return ranks
}

// RankOrder returns the side indices in ascending rank order, sides of equal
// rank keeping their input order.
func RankOrder(ranks []int) []int {
	order := InputRanks(len(ranks))
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(ranks[a], ranks[b]) })

	return order
}
