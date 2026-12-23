package rating

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// Compile-time assertions: the home duel provably satisfies both adapters it is
// meant to exercise.
var _ Duel[seat] = (*homeDuel)(nil)

var _ System[seat] = (*homeDuel)(nil)

// homePoints is what the home side of a home duel gains from a draw.
const homePoints = 0.5

// seat is the skill of the home duel: the points a side carries and the input
// index of that side, so that a duel can tell the sides apart.
type seat struct {
	index  int
	points float64
}

// Score returns the points.
func (s seat) Score() float64 { return s.points }

// ask is one duel a home duel was asked to rate: the input index of the side
// it was asked about first, as the home side, the index of the other side and
// the outcome it was given, seen from the home side.
type ask struct {
	home    int
	away    int
	outcome Outcome
}

// homeDuel is a duel with a home advantage for tests only: the side it is
// asked about first is at home, a win moves one point from the loser to the
// winner, a draw moves half a point from the away side to the home side, and
// every duel it is asked about is recorded.
type homeDuel struct {
	start float64
	asked []ask
}

// newHomeDuel returns a home duel whose newcomers start with start points.
func newHomeDuel(start float64) *homeDuel {
	return &homeDuel{start: start}
}

// Newcomer returns the skill of a side that has not been given an index.
func (d *homeDuel) Newcomer() seat {
	return seat{index: -1, points: d.start}
}

// Duel returns both skills after the home side played against the away side
// and finished with outcome, seen from the home side: a win moves one point
// from the away side to the home side, a loss the reverse and a draw half a
// point to the home side. It records the duel; any other outcome is an error.
func (d *homeDuel) Duel(home, away seat, outcome Outcome) (seat, seat, error) {
	d.asked = append(d.asked, ask{home: home.index, away: away.index, outcome: outcome})

	change, err := homeChange(outcome)
	if err != nil {
		return seat{}, seat{}, err
	}

	return seat{index: home.index, points: home.points + change},
		seat{index: away.index, points: away.points - change}, nil
}

// Rate replays the match as one duel per pair of sides.
func (d *homeDuel) Rate(skills []seat, m Match) ([]seat, error) {
	return Pairwise(d).Rate(skills, m)
}

// homeChange returns what the home side of a home duel gains from outcome.
func homeChange(outcome Outcome) (float64, error) {
	switch outcome {
	case Win:
		return 1, nil
	case Loss:
		return -1, nil
	case Draw:
		return homePoints, nil
	default:
		return 0, errorcontext.Of(ErrUnsupported, "outcome is %d, it must be Win, Draw or Loss", outcome)
	}
}

// TestPairwiseHomeSide checks that a pairwise replay asks every duel about the
// side with the lower input index first, the home side of a duel system with a
// home advantage, in the rank order of the pairs, and with the outcome the
// ranks of the two sides imply, seen from that side.
func TestPairwiseHomeSide(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		match  Match
		want   []ask
		result []float64
	}{
		{
			"two sides in input order: side 0 wins at home",
			Match{},
			[]ask{{home: 0, away: 1, outcome: Win}},
			[]float64{11, 9},
		},
		{
			"two sides, ranks {1, 0}: side 0 loses at home",
			Match{Ranks: []int{1, 0}},
			[]ask{{home: 0, away: 1, outcome: Loss}},
			[]float64{9, 11},
		},
		{
			"three sides, ranks {2, 0, 1}",
			Match{Ranks: []int{2, 0, 1}},
			[]ask{{home: 1, away: 2, outcome: Win}, {home: 0, away: 1, outcome: Loss}, {home: 0, away: 2, outcome: Loss}},
			[]float64{8, 12, 10},
		},
		{
			"three sides, ranks {1, 2, 0}",
			Match{Ranks: []int{1, 2, 0}},
			[]ask{{home: 0, away: 2, outcome: Loss}, {home: 1, away: 2, outcome: Loss}, {home: 0, away: 1, outcome: Win}},
			[]float64{10, 8, 12},
		},
		{
			"three sides, ranks {1, 0, 1}: the tied sides draw",
			Match{Ranks: []int{1, 0, 1}},
			[]ask{{home: 0, away: 1, outcome: Loss}, {home: 1, away: 2, outcome: Win}, {home: 0, away: 2, outcome: Draw}},
			[]float64{9.5, 12, 8.5},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkHomeSide(t, tc.match, tc.want, tc.result)
		})
	}
}

// checkHomeSide replays m on three seated sides with a home duel and checks
// the duels it was asked, in order, and the points the sides end with.
func checkHomeSide(t *testing.T, m Match, want []ask, result []float64) {
	t.Helper()

	duel := newHomeDuel(10)

	skills := []seat{{index: 0, points: 10}, {index: 1, points: 10}, {index: 2, points: 10}}
	skills = skills[:len(m.Ranks)]

	got, err := Pairwise(duel).Rate(skills, m)
	if err != nil {
		t.Fatalf("Rate(%v) error: %v", m.Ranks, err)
	}

	if !slices.Equal(duel.asked, want) {
		t.Errorf("Rate(%v) asked the duels %v, want %v", m.Ranks, duel.asked, want)
	}

	for _, a := range duel.asked {
		if a.home > a.away {
			t.Errorf("Rate(%v) asked about side %d at home against side %d, want the lower input index first",
				m.Ranks, a.home, a.away)
		}
	}

	if points := scored(got); !slices.Equal(points, result) {
		t.Errorf("Rate(%v) = %v, want %v", m.Ranks, points, result)
	}
}

// scored returns the points of every seated side.
func scored(skills []seat) []float64 {
	points := make([]float64, len(skills))
	for side, s := range skills {
		points[side] = s.points
	}

	return points
}
