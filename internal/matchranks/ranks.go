// Package matchranks holds the ranks of a match and their order: InputRanks gives
// the ranks of a match whose finishing order is its input order, and RankOrder
// gives the side indices in ascending rank order. The pairwise adapter,
// TrueSkill, OpenSkill and the conformance suite share them.
package matchranks

import (
	"cmp"
	"slices"
)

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
