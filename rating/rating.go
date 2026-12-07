// Package rating defines the contract every rating system in the library implements:
// a skill value, a description of how a match finished, validation of that description
// and the helpers shared by all systems. Concrete systems only supply the Skill type
// and the update rule; everything else is built on the declarations here.
package rating

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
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

// Sentinel errors returned by CheckMatch and by rating systems.
var (
	// ErrTooFewSides is returned when a match has fewer than two sides.
	ErrTooFewSides = errors.New("rating: a match needs at least two sides")
	// ErrRankCount is returned when Ranks does not have one entry per side.
	ErrRankCount = errors.New("rating: ranks need one entry per side")
	// ErrNegativeRank is returned when a rank is below zero.
	ErrNegativeRank = errors.New("rating: ranks cannot be negative")
	// ErrWeightCount is returned when Weights does not match the side member counts.
	ErrWeightCount = errors.New("rating: weights need one entry per side member")
	// ErrInvalidWeight is returned when a weight is negative or not finite.
	ErrInvalidWeight = errors.New("rating: weights must be finite and non-negative")
	// ErrNonFiniteSkill is returned when a skill value is NaN or infinite.
	ErrNonFiniteSkill = errors.New("rating: skill is not a finite number")
	// ErrUnsupported is returned when a system cannot rate a kind of match.
	ErrUnsupported = errors.New("rating: this system does not support that match")
)

// CheckMatch validates m for a match whose sides have the given member counts.
// A nil Ranks or Weights is valid; otherwise both must describe every side.
func CheckMatch(members []int, m Match) error {
	if len(members) < minSides {
		return fmt.Errorf("%w: got %d", ErrTooFewSides, len(members))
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
		return fmt.Errorf("%w: got %d for %d sides", ErrRankCount, len(ranks), sides)
	}

	for side, rank := range ranks {
		if rank < 0 {
			return fmt.Errorf("%w: side %d has rank %d", ErrNegativeRank, side, rank)
		}
	}

	return nil
}

func checkWeights(members []int, weights [][]float64) error {
	if weights == nil {
		return nil
	}

	if len(weights) != len(members) {
		return fmt.Errorf("%w: got %d sides for %d", ErrWeightCount, len(weights), len(members))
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
		return fmt.Errorf("%w: side %d got %d for %d members", ErrWeightCount, side, len(weights), want)
	}

	for member, w := range weights {
		if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
			return fmt.Errorf("%w: side %d member %d is %v", ErrInvalidWeight, side, member, w)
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
// order: side i has rank i.
func InputRanks(sides int) []int {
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
