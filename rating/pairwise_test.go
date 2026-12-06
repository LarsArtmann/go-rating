package rating

import (
	"errors"
	"slices"
	"testing"
)

// newcomers returns n fresh skills from d.
func newcomers(d tallyDuel, n int) []tally {
	out := make([]tally, n)
	for i := range out {
		out[i] = d.Newcomer()
	}

	return out
}

// tallies builds a want slice from point values.
func tallies(points ...float64) []tally {
	out := make([]tally, len(points))
	for i, p := range points {
		out[i] = tally{p}
	}

	return out
}

func TestPairwise(t *testing.T) {
	t.Parallel()

	duel := newTallyDuel(10)

	tests := []struct {
		name   string
		skills []tally
		match  Match
		want   []tally
	}{
		{"two equal newcomers, zero match", newcomers(duel, 2), Match{}, tallies(11, 9)},
		{"ranks {1,0} reverse the result", newcomers(duel, 2), Match{Ranks: []int{1, 0}}, tallies(9, 11)},
		{"Tie(2) draws every pair", newcomers(duel, 2), Tie(2), tallies(10, 10)},
		// Three distinct ranks: all three pairs play, so side 1 also gains a
		// point off side 2 after losing to side 0 (12, 10, 8 - not 12, 9, 9).
		{"three distinct ranks, zero match", newcomers(duel, 3), Match{}, tallies(12, 10, 8)},
		// Ranks {0,1,1}: the leader beats both others; the tied tail draws, so
		// side 1 stays at 9 and side 2 at 9.
		{"ranks {0,1,1}: tied tail draws", newcomers(duel, 3), Match{Ranks: []int{0, 1, 1}}, tallies(12, 9, 9)},
		// Ranks {2,0,1}: play order is sides 1, 2, 0, so input side 1 wins
		// twice; results stay in input order.
		{"ranks {2,0,1} reorder the play", newcomers(duel, 3), Match{Ranks: []int{2, 0, 1}}, tallies(8, 12, 10)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkRate(t, tc.skills, tc.match, tc.want)
		})
	}
}

func TestPairwiseErrors(t *testing.T) {
	t.Parallel()

	duel := newTallyDuel(10)

	tests := []struct {
		name   string
		skills []tally
		match  Match
		want   error
	}{
		{"one side", newcomers(duel, 1), Match{}, ErrTooFewSides},
		{"ranks of the wrong length", newcomers(duel, 2), Match{Ranks: []int{0}}, ErrRankCount},
		{
			"weights {0.5} and {1} on two sides",
			newcomers(duel, 2),
			Match{Weights: [][]float64{{0.5}, {1}}},
			ErrUnsupported,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Pairwise(duel).Rate(tc.skills, tc.match)
			if !errors.Is(err, tc.want) {
				t.Errorf("Rate error = %v, want %v", err, tc.want)
			}

			if got != nil {
				t.Errorf("Rate = %v, want nil slice on error", got)
			}
		})
	}
}

func checkRate(t *testing.T, skills []tally, m Match, want []tally) {
	t.Helper()

	before := append([]tally(nil), skills...)

	got, err := Pairwise(newTallyDuel(10)).Rate(skills, m)
	if err != nil {
		t.Fatalf("Rate returned error: %v", err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("Rate = %v, want %v", got, want)
	}

	if !slices.Equal(skills, before) {
		t.Errorf("input slice changed to %v, want %v", skills, before)
	}

	if &got[0] == &skills[0] {
		t.Error("Rate returned the input slice, want a new slice")
	}
}
