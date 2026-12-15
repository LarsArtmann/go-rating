package fit

import (
	"testing"
)

// rosterCase is one row of TestRoster: the calls to make on a fresh roster and
// the competitors the roster must end up holding.
type rosterCase[K comparable] struct {
	name  string
	calls []K
	order []K
}

// TestRoster checks the shared first-seen list of competitors, once for a
// string roster and once for an int roster to show the type parameter is free.
func TestRoster(t *testing.T) {
	t.Parallel()

	for _, tt := range []rosterCase[string]{
		{"zero value works without a constructor", []string{"ann", "bob"}, []string{"ann", "bob"}},
		{"an unused roster is empty", nil, nil},
		{"numbers follow the first-seen order", []string{"ann", "bob", "cy"}, []string{"ann", "bob", "cy"}},
		{"a repeat keeps its first number", []string{"ann", "bob", "ann"}, []string{"ann", "bob"}},
		{"Competitors returns the first-seen order", []string{"bob", "ann", "bob", "cy"}, []string{"bob", "ann", "cy"}},
		{"Len counts", []string{"ann", "bob", "ann", "cy"}, []string{"ann", "bob", "cy"}},
	} {
		runCase(t, "string ", tt)
	}

	for _, tt := range []rosterCase[int]{
		{"zero value works without a constructor", []int{7, 3}, []int{7, 3}},
		{"an unused roster is empty", nil, nil},
		{"numbers follow the first-seen order", []int{7, 3, 5}, []int{7, 3, 5}},
		{"a repeat keeps its first number", []int{7, 3, 7}, []int{7, 3}},
		{"Competitors returns the first-seen order", []int{3, 7, 3, 5}, []int{3, 7, 5}},
		{"Len counts", []int{7, 3, 7, 5}, []int{7, 3, 5}},
	} {
		runCase(t, "int ", tt)
	}
}

// runCase checks one rosterCase: every call returns its position in the
// first-seen order, Competitors returns that order and Len counts it.
func runCase[K comparable](t *testing.T, prefix string, tt rosterCase[K]) {
	t.Helper()

	t.Run(prefix+tt.name, func(t *testing.T) {
		t.Parallel()

		var roster Roster[K]

		for i, call := range tt.calls {
			want := position(tt.order, call)

			if got := roster.Number(call); got != want {
				t.Errorf("call %d: Number(%v) = %d, want %d", i, call, got, want)
			}
		}

		if got := roster.Competitors(); !equal(got, tt.order) {
			t.Errorf("Competitors() = %v, want %v", got, tt.order)
		}

		if got := roster.Len(); got != len(tt.order) {
			t.Errorf("Len() = %d, want %d", got, len(tt.order))
		}
	})
}

// position returns where competitor sits in order, or -1 when it is missing.
func position[K comparable](order []K, competitor K) int {
	for i, seen := range order {
		if seen == competitor {
			return i
		}
	}

	return -1
}

// equal reports whether the two slices hold the same competitors in the same order.
func equal[K comparable](got, want []K) bool {
	if len(got) != len(want) {
		return false
	}

	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}

	return true
}
