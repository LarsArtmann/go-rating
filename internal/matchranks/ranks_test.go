package matchranks

import (
	"math"
	"slices"
	"testing"
)

// TestInputRanks checks the ranks of a match in input order, and that a
// number of sides that is not positive answers nil instead of a panic.
func TestInputRanks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		sides int
		want  []int // nil when the call answers nil
	}{
		{"no sides", 0, nil},
		{"one side", 1, []int{0}},
		{"four sides", 4, []int{0, 1, 2, 3}},
		{"one side fewer than none", -1, nil},
		{"the smallest int", math.MinInt, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := InputRanks(tc.sides)

			if len(got) != len(tc.want) || (got == nil) != (tc.want == nil) {
				t.Fatalf("InputRanks(%d) = %v, want %v", tc.sides, got, tc.want)
			}

			for side, rank := range got {
				if rank != side {
					t.Errorf("InputRanks(%d)[%d] = %d, want %d", tc.sides, side, rank, side)
				}
			}
		})
	}
}

func TestRankOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		ranks []int
		want  []int
	}{
		{"nil", nil, nil},
		{"ascending", []int{0, 1, 2}, []int{0, 1, 2}},
		{"descending", []int{2, 0, 1}, []int{1, 2, 0}},
		{"tie keeps input order", []int{1, 1, 0}, []int{2, 0, 1}},
		{"all tied", []int{0, 0, 0}, []int{0, 1, 2}},
		{"two tie pairs", []int{3, 1, 3, 1}, []int{1, 3, 0, 2}},
		{"three tie pairs", []int{2, 0, 2, 1, 0, 1}, []int{1, 4, 3, 5, 0, 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := RankOrder(tc.ranks)

			if !slices.Equal(got, tc.want) {
				t.Errorf("RankOrder(%v) = %v, want %v", tc.ranks, got, tc.want)
			}
		})
	}
}
