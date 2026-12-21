package rating

import (
	"slices"
	"testing"
)

func TestInputRanks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		sides int
	}{
		{"no sides", 0},
		{"one side", 1},
		{"four sides", 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := InputRanks(tc.sides)

			if len(got) != tc.sides {
				t.Fatalf("len(InputRanks(%d)) = %d, want %d", tc.sides, len(got), tc.sides)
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
