// This file tests Rate, Duel and ExpectedScore of Glicko-2: the order of the sides, the duel and the expected score with three sides.

package glicko2

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestDuel_Loss checks the winner, the loser, swap symmetry and a draw.
func TestDuel_Loss(t *testing.T) {
	t.Parallel()

	system := Default()
	a, b := system.Newcomer(), system.Newcomer()

	won, lost, err := system.Duel(a, b, rating.Win)
	if err != nil {
		t.Fatalf("Duel(win): %v", err)
	}

	t.Run("winner matches the recomputation", func(t *testing.T) {
		t.Parallel()

		assertSkillNear(t, won, duelWinner, formulaTolerance)
	})
	t.Run("loser drops by the winner's gain", func(t *testing.T) {
		t.Parallel()

		assertNear(t, "rating", lost.Rating, 3000-won.Rating, duelSwapTolerance)
	})
	t.Run("swapping the duel swaps the results", func(t *testing.T) {
		t.Parallel()

		duelSwapCheck(t, system, a, b)
	})
	t.Run("draw leaves both newcomers at 1500", func(t *testing.T) {
		t.Parallel()

		drawnA, drawnB, err := system.Duel(a, b, rating.Draw)
		if err != nil {
			t.Fatalf("Duel(draw): %v", err)
		}

		if drawnA.Rating != 1500 || drawnB.Rating != 1500 {
			t.Errorf("draw ratings = %v, %v, want 1500, 1500", drawnA.Rating, drawnB.Rating)
		}
	})
}

// duelSwapCheck fails unless Duel(a,b,Loss) equals the swapped Duel(b,a,Win).
func duelSwapCheck(t *testing.T, system *Glicko2, a, b Skill) {
	t.Helper()

	aLoss, bWin, err := system.Duel(a, b, rating.Loss)
	if err != nil {
		t.Fatalf("Duel(loss): %v", err)
	}

	bWinSwap, aLossSwap, err := system.Duel(b, a, rating.Win)
	if err != nil {
		t.Fatalf("Duel(win): %v", err)
	}

	assertSkillNear(t, aLoss, aLossSwap, duelSwapTolerance)
	assertSkillNear(t, bWin, bWinSwap, duelSwapTolerance)
}

// TestRate checks a ranked three-way match and the one-side rejection.
func TestRate(t *testing.T) {
	t.Parallel()

	system := Default()

	t.Run("ranks 0,1,1 rate the winner above the tied pair", func(t *testing.T) {
		t.Parallel()

		rateRankOrder(t, system)
	})
	t.Run("one side is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := system.Rate([]Skill{system.Newcomer()}, rating.Match{})
		if !errors.Is(err, rating.ErrTooFewSides) {
			t.Fatalf("Rate() error = %v, want %v", err, rating.ErrTooFewSides)
		}
	})
}

// rateRankOrder rates three newcomers with ranks 0,1,1 (winner against both
// others, then the tied pair) and checks the winner above 1500, pair below.
func rateRankOrder(t *testing.T, system *Glicko2) {
	t.Helper()

	comer := system.Newcomer()

	got, err := system.Rate([]Skill{comer, comer, comer}, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate(): %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("Rate() returned %d skills, want 3", len(got))
	}

	for side, skill := range got {
		if !isUsable(skill.Rating) {
			t.Errorf("side %d rating = %v, want finite", side, skill.Rating)
		}

		if side == 0 && skill.Rating <= 1500 {
			t.Errorf("side 0 rating = %v, want above 1500", skill.Rating)
		}

		if side > 0 && skill.Rating >= 1500 {
			t.Errorf("side %d rating = %v, want below 1500", side, skill.Rating)
		}
	}
}

// TestExpectedScore_ThreeSides checks three equal newcomers and the rejections.
func TestExpectedScore_ThreeSides(t *testing.T) {
	t.Parallel()

	system := Default()
	comer := system.Newcomer()

	t.Run("three equal newcomers expect 0.5 each", func(t *testing.T) {
		t.Parallel()

		got, err := system.ExpectedScore([]Skill{comer, comer, comer})
		if err != nil {
			t.Fatalf("ExpectedScore(): %v", err)
		}

		if len(got) != 3 || got[0] != got[1] || got[1] != got[2] {
			t.Fatalf("ExpectedScore() = %v, want three equal values", got)
		}

		assertNear(t, "score", got[0], 0.5, formulaTolerance) // python recomputation: (0.5+0.5)/2
	})
	t.Run("one side is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := system.ExpectedScore([]Skill{comer})
		if !errors.Is(err, rating.ErrTooFewSides) {
			t.Fatalf("ExpectedScore() error = %v, want %v", err, rating.ErrTooFewSides)
		}
	})
	t.Run("NaN rating is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := system.ExpectedScore([]Skill{comer, {Rating: math.NaN(), Deviation: 350, Volatility: 0.06}})
		if !errors.Is(err, rating.ErrNonFiniteSkill) {
			t.Fatalf("ExpectedScore() error = %v, want %v", err, rating.ErrNonFiniteSkill)
		}
	})
}
