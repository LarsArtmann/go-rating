package fit

import (
	"math"
	"slices"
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
			want := slices.Index(tt.order, call)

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
func position[K comparable](order []K, competitor K) int { return slices.Index(order, competitor) }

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

// keyed is a struct key: comparable, and not equal to itself while its score
// is a NaN.
type keyed struct {
	name  string
	score float64
}

// selfEqualCase is one key of TestSelfEqual with the answer SelfEqual must give.
type selfEqualCase[K comparable] struct {
	name string
	key  K
	want bool
}

// TestSelfEqual checks that a key which does not compare equal to itself is
// told apart from an ordinary one: a NaN float and a struct holding one never
// find their entry in a map.
func TestSelfEqual(t *testing.T) {
	t.Parallel()

	t.Run("float64", func(t *testing.T) {
		t.Parallel()

		checkSelfEqual(t, []selfEqualCase[float64]{
			{name: "NaN", key: math.NaN(), want: false},
			{name: "zero", key: 0, want: true},
			{name: "an ordinary float", key: 1.5, want: true},
			{name: "positive infinity", key: math.Inf(1), want: true},
			{name: "negative infinity", key: math.Inf(-1), want: true},
		})
	})

	t.Run("struct", func(t *testing.T) {
		t.Parallel()

		checkSelfEqual(t, []selfEqualCase[keyed]{
			{name: "holding a NaN", key: keyed{name: "ada", score: math.NaN()}, want: false},
			{name: "ordinary", key: keyed{name: "ada", score: 1.5}, want: true},
		})
	})

	t.Run("string", func(t *testing.T) {
		t.Parallel()

		checkSelfEqual(t, []selfEqualCase[string]{{name: "an ordinary key", key: "ada", want: true}})
	})
}

// checkSelfEqual runs one table of TestSelfEqual: every key must give its answer.
func checkSelfEqual[K comparable](t *testing.T, cases []selfEqualCase[K]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := SelfEqual(tc.key); got != tc.want {
				t.Errorf("SelfEqual(%v) = %t, want %t", tc.key, got, tc.want)
			}
		})
	}
}
