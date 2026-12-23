package elo

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkDuel measures Duel of two newcomers with one decided outcome: the
// online zero-sum update of a two-sided match, including the checks the
// system runs first.
func BenchmarkDuel(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	a := system.Newcomer()
	bSkill := system.Newcomer()
	outcome := rating.Win

	var winner, loser Skill

	var err error

	for b.Loop() {
		winner, loser, err = system.Duel(a, bSkill, outcome)
	}

	if err != nil {
		b.Fatalf("Duel returned error: %v", err)
	}

	if winner.Rating <= loser.Rating || winner.Rating <= a.Rating {
		b.Fatalf("Duel produced %v and %v, want a win to raise the winner above 1500", winner, loser)
	}
}

// BenchmarkRate_ThreeSides measures Rate of three newcomers on a match whose
// ranks name side 1 of three the winner, side 2 second, and side 0 last: the
// pairwise replay of a three-sided match as one duel per ordered pair of
// sides in rank order.
func BenchmarkRate_ThreeSides(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	skills := []Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}
	m := rating.Match{Ranks: []int{2, 0, 1}}

	var rated []Skill

	var err error

	for b.Loop() {
		rated, err = system.Rate(skills, m)
	}

	if err != nil {
		b.Fatalf("Rate returned error: %v", err)
	}

	if len(rated) != len(skills) || rated[2].Rating <= rated[0].Rating {
		b.Fatalf("Rate returned %v, want %d skills with the winner rated highest", rated, len(skills))
	}
}

// BenchmarkExpectedScore measures ExpectedScore of two newcomers: the
// two-sided expected-score formula with the home side first.
func BenchmarkExpectedScore(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	skills := []Skill{system.Newcomer(), system.Newcomer()}

	var scores []float64

	var err error

	for b.Loop() {
		scores, err = system.ExpectedScore(skills)
	}

	if err != nil {
		b.Fatalf("ExpectedScore returned error: %v", err)
	}

	if len(scores) != 2 || scores[0]+scores[1] != 1.0 {
		b.Fatalf("ExpectedScore returned %v, want two scores summing to one", scores)
	}
}
