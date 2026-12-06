package rating

import (
	"errors"
	"testing"
)

// Compile-time assertions: the fake duel provably satisfies both adapters it
// is meant to exercise.
var _ Duel[tally] = tallyDuel{}

var _ System[tally] = tallyDuel{}

// tally is the skill of the test duel: a plain point score.
type tally struct{ Points float64 }

func (t tally) Score() float64 { return t.Points }

// tallyDuel is a Duel for tests only: a win moves one point from the loser to
// the winner and a draw changes nothing.
type tallyDuel struct{ start float64 }

// newTallyDuel returns a test duel whose newcomers start with start points.
func newTallyDuel(start float64) tallyDuel {
	return tallyDuel{start: start}
}

// Newcomer returns the skill of a competitor with no history.
func (d tallyDuel) Newcomer() tally {
	return tally{d.start}
}

// Duel returns both skills after a played against b and finished with outcome,
// seen from a's side: a win moves one point from b to a, a loss the reverse
// and a draw leaves both unchanged. Any other outcome is an error.
func (d tallyDuel) Duel(a, b tally, outcome Outcome) (tally, tally, error) {
	switch outcome {
	case Win:
		return tally{a.Points + 1}, tally{b.Points - 1}, nil
	case Loss:
		return tally{a.Points - 1}, tally{b.Points + 1}, nil
	case Draw:
		return a, b, nil
	default:
		return tally{}, tally{}, errors.New("rating: unknown outcome")
	}
}

// Rate returns the posterior skills after the sides with the given prior
// skills finished the match described by m.
func (d tallyDuel) Rate(skills []tally, m Match) ([]tally, error) {
	return Pairwise(d).Rate(skills, m)
}

func TestTallyDuel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		start   float64
		outcome Outcome
		a       float64
		b       float64
	}{
		{"win", 10, Win, 11, 9},
		{"loss", 10, Loss, 9, 11},
		{"draw", 10, Draw, 10, 10},
		{"win from 0", 0, Win, 1, -1},
		{"loss from 100", 100, Loss, 99, 101},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTallyDuel(tc.start)

			a, b, err := d.Duel(d.Newcomer(), d.Newcomer(), tc.outcome)
			if err != nil {
				t.Fatalf("Duel(%v) returned error: %v", tc.outcome, err)
			}

			if got := a.Score(); got != tc.a {
				t.Errorf("a's score = %v, want %v", got, tc.a)
			}

			if got := b.Score(); got != tc.b {
				t.Errorf("b's score = %v, want %v", got, tc.b)
			}
		})
	}
}
