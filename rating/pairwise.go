package rating

import (
	"cmp"
	"fmt"
	"slices"
)

// membersPerSide is the number of competitors on one side of a pairwise match.
const membersPerSide = 1

// fullParticipation is the weight of a member who plays the whole match; a
// pairwise duel has no notion of partial play, so it is the only accepted weight.
const fullParticipation = 1.0

// Pairwise turns a two-sided Duel into a System for matches with any number of
// sides: it replays the match as one duel per ordered pair of sides in rank
// order, an earlier side wins against a lower-ranked side and equal ranks draw,
// and each side's skill carries forward from one duel to the next. Every side
// has one member and only full participation is supported.
func Pairwise[S Skill](duel Duel[S]) System[S] {
	return pairwise[S]{duel: duel}
}

// pairwise rates many-sided matches by splitting them into duels.
type pairwise[S Skill] struct {
	duel Duel[S]
}

// Newcomer returns the underlying duel system's skill for a competitor with
// no history.
func (p pairwise[S]) Newcomer() S {
	return p.duel.Newcomer()
}

// Rate returns the posterior skills after the sides with the given prior
// skills finished the match described by m; the inputs are never modified and
// the results keep the input order. A rejected match returns a nil slice and
// one of this package's errors.
func (p pairwise[S]) Rate(skills []S, m Match) ([]S, error) {
	if err := p.check(skills, m); err != nil {
		return nil, err
	}

	states := make([]S, len(skills))
	copy(states, skills)
	ranks := rankBySide(len(states), m.Ranks)

	order := finishingOrder(ranks)
	if err := p.playAll(states, order, ranks); err != nil {
		return nil, err
	}

	return states, nil
}

// check validates m for one member per side and rejects every weight that is
// not full participation, because a pairwise duel cannot express partial play.
func (p pairwise[S]) check(skills []S, m Match) error {
	members := make([]int, len(skills))
	for side := range members {
		members[side] = membersPerSide
	}

	if err := CheckMatch(members, m); err != nil {
		return fmt.Errorf("pairwise: %w", err)
	}

	for side, sideWeights := range m.Weights {
		for member, w := range sideWeights {
			if w != fullParticipation {
				return fmt.Errorf("%w: side %d member %d has weight %v", ErrUnsupported, side, member, w)
			}
		}
	}

	return nil
}

// rankBySide returns each side's finishing rank; nil ranks means the input
// order is the finishing order, so side i gets rank i.
func rankBySide(sides int, ranks []int) []int {
	if ranks != nil {
		return ranks
	}

	bySide := make([]int, sides)
	for side := range bySide {
		bySide[side] = side
	}

	return bySide
}

// finishingOrder returns the side indices sorted by rank ascending, with a
// stable sort so equal ranks keep input order.
func finishingOrder(ranks []int) []int {
	order := make([]int, len(ranks))
	for side := range order {
		order[side] = side
	}

	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(ranks[a], ranks[b]) })

	return order
}

// playAll runs one duel for every pair of sides in finishing order, earlier
// against later, writing both posterior skills back before the next pair so a
// side's skill carries forward from one duel to the next.
func (p pairwise[S]) playAll(states []S, order, ranks []int) error {
	for pos, earlier := range order {
		for _, later := range order[pos+1:] {
			outcome := Win
			if ranks[earlier] == ranks[later] {
				outcome = Draw
			}

			a, b, err := p.duel.Duel(states[earlier], states[later], outcome)
			if err != nil {
				return fmt.Errorf("pairwise: duel between sides %d and %d: %w", earlier, later, err)
			}

			states[earlier], states[later] = a, b
		}
	}

	return nil
}
