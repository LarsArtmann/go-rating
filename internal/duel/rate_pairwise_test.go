// This file tests RatePairwise, the check-then-replay sequence of a duel system.

package duel

import (
	"errors"
	"reflect"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// pairDuel is a duel system for the RatePairwise test: its duels count
// themselves and rate a up one point for a win and down one for a loss.
type pairDuel struct {
	duels int
}

// Newcomer returns a skill with no rating.
func (pairDuel) Newcomer() skill { return skill{} }

// Duel rates a up one point for a win and down one for a loss, and b the
// other way around, and counts itself.
func (d *pairDuel) Duel(a, b skill, outcome rating.Outcome) (skill, skill, error) {
	change := map[rating.Outcome]int{rating.Win: 1, rating.Loss: -1}[outcome]
	d.duels++

	return skill{a.rating + change}, skill{b.rating - change}, nil
}

// Rate replays the match as one duel per ordered pair of sides.
func (d *pairDuel) Rate(skills []skill, m rating.Match) ([]skill, error) {
	return rating.Pairwise(d).Rate(skills, m)
}

// TestRatePairwise checks that a rejected match returns the check's error
// before any duel is rated, that an accepted match is rated like a direct
// pairwise replay, and that an error of the replay comes back unchanged.
func TestRatePairwise(t *testing.T) {
	t.Parallel()

	system := &pairDuel{}

	got, err := RatePairwise(system, []skill{{1}, {2}}, rating.Match{}, func([]skill) error { return errInvalid })
	if !errors.Is(err, errInvalid) || got != nil {
		t.Errorf("RatePairwise of a rejected match = %v, %v; want the error and no skills", got, err)
	}

	if system.duels != 0 {
		t.Errorf("RatePairwise played %d duels for a rejected match, want none", system.duels)
	}

	accept := func([]skill) error { return nil }
	match := rating.Match{Ranks: []int{2, 0, 1}}

	want, err := rating.Pairwise(&pairDuel{}).Rate([]skill{{1}, {2}, {3}}, match)
	if err != nil {
		t.Fatalf("rating.Pairwise: %v", err)
	}

	rated, err := RatePairwise(&pairDuel{}, []skill{{1}, {2}, {3}}, match, accept)
	if err != nil || !reflect.DeepEqual(rated, want) {
		t.Errorf("RatePairwise of three sides = %v, %v; want the replay's skills with no error", rated, err)
	}

	got, err = RatePairwise(&pairDuel{}, []skill{{1}}, rating.Match{}, accept)
	if !errors.Is(err, rating.ErrTooFewSides) || got != nil {
		t.Errorf("RatePairwise of one side = %v, %v; want ErrTooFewSides and no skills", got, err)
	}
}
