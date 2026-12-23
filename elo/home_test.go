package elo

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// homeSideCase is one two-sided match between newcomers with the outcome its
// duel is played with, seen from the home side, and the ratings the Elo
// expectation of a home side rated 50 points up gives.
type homeSideCase struct {
	name    string
	match   rating.Match
	outcome rating.Outcome
	want    []float64
}

// TestRate_HomeSide checks that Rate of two sides is their duel with the side
// of the lower input index at home: a match whose input order is the finishing
// order is a home win and ranks {1, 0} a home loss, each equal to Duel to the
// last digit and to the published numbers.
func TestRate_HomeSide(t *testing.T) {
	t.Parallel()

	system, err := New(HomeAdvantage(50))
	if err != nil {
		t.Fatalf("New(HomeAdvantage(50)) error: %v", err)
	}

	for _, tc := range homeSideCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkHomeSide(t, system, tc)
		})
	}
}

// homeSideCases lists the two two-sided matches between newcomers that differ
// in who wins.
func homeSideCases() []homeSideCase {
	return []homeSideCase{
		{
			name:    "input order is the finishing order: side 0 wins at home",
			match:   rating.Match{},
			outcome: rating.Win,
			want:    []float64{1513.7131802429317, 1486.2868197570683},
		},
		{
			name:    "ranks {1, 0}: side 0 loses at home",
			match:   rating.Match{Ranks: []int{1, 0}},
			outcome: rating.Loss,
			want:    []float64{1481.7131802429317, 1518.2868197570683},
		},
	}
}

// checkHomeSide rates tc.match and checks both posteriors against the duel
// that tc.outcome describes and against the published ratings of tc.want.
func checkHomeSide(t *testing.T, system *Elo, tc homeSideCase) {
	t.Helper()

	newcomer := system.Newcomer()

	home, away, err := system.Duel(newcomer, newcomer, tc.outcome)
	if err != nil {
		t.Fatalf("Duel(%v) error: %v", tc.outcome, err)
	}

	got, err := system.Rate([]Skill{newcomer, newcomer}, tc.match)
	if err != nil {
		t.Fatalf("Rate(%v) error: %v", tc.match.Ranks, err)
	}

	if got[0] != home || got[1] != away {
		t.Errorf("Rate(%v) = %v, want the duel %v", tc.match.Ranks, got, []Skill{home, away})
	}

	if ratings := ratingsOf(got); !slices.Equal(ratings, tc.want) {
		t.Errorf("Rate(%v) = %v, want %v", tc.match.Ranks, ratings, tc.want)
	}
}

// ratingsOf returns the rating of every skill.
func ratingsOf(skills []Skill) []float64 {
	ratings := make([]float64, len(skills))
	for side, s := range skills {
		ratings[side] = s.Rating
	}

	return ratings
}

// TestRate_HomeSideThreeSides checks a three-sided replay with a home
// advantage against the duels played by hand in rank order, each with the
// side of the lower input index at home and the outcome its ranks imply.
func TestRate_HomeSideThreeSides(t *testing.T) {
	t.Parallel()

	system, err := New(HomeAdvantage(50))
	if err != nil {
		t.Fatalf("New(HomeAdvantage(50)) error: %v", err)
	}

	newcomer := system.Newcomer()

	// Ranks {1, 0, 2} play the pairs (1, 0), (1, 2) and (0, 2) in that order.
	want := []Skill{newcomer, newcomer, newcomer}
	want[0], want[1] = mustDuel(t, system, want[0], want[1], rating.Loss)
	want[1], want[2] = mustDuel(t, system, want[1], want[2], rating.Win)
	want[0], want[2] = mustDuel(t, system, want[0], want[2], rating.Win)

	got, err := system.Rate([]Skill{newcomer, newcomer, newcomer}, rating.Match{Ranks: []int{1, 0, 2}})
	if err != nil {
		t.Fatalf("Rate of ranks [1 0 2] error: %v", err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("Rate of ranks [1 0 2] = %v, want the duels played by hand %v", got, want)
	}
}

// mustDuel plays one duel and ends the test on its error.
func mustDuel(t *testing.T, system *Elo, a, b Skill, outcome rating.Outcome) (Skill, Skill) {
	t.Helper()

	home, away, err := system.Duel(a, b, outcome)
	if err != nil {
		t.Fatalf("Duel(%v, %v, %v) error: %v", a, b, outcome, err)
	}

	return home, away
}
