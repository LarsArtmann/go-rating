// This file tests the predictions of an OpenSkill system: the rejections of PredictWin and PredictDraw, and the conservative ranking key.

package openskill

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestPredict_Rejects checks refused predictions and equal-newcomer probabilities.
func TestPredict_Rejects(t *testing.T) {
	t.Parallel()

	system := Default()
	newcomer := system.Newcomer()

	t.Run("one team", func(t *testing.T) {
		t.Parallel()

		_, err := system.PredictWin([][]Skill{{newcomer}})
		failIf(t, err, rating.ErrTooFewSides)
		_, err = system.PredictDraw([][]Skill{{newcomer}})
		failIf(t, err, rating.ErrTooFewSides)
	})
	t.Run("expected score one side", func(t *testing.T) {
		t.Parallel()

		_, err := system.ExpectedScore([]Skill{newcomer})
		failIf(t, err, rating.ErrTooFewSides)
	})
	t.Run("two equal newcomers", func(t *testing.T) {
		t.Parallel()

		wins, err := system.PredictWin([][]Skill{{newcomer}, {newcomer}})
		noErr(t, err, "PredictWin")
		withinFloats(t, wins, []float64{0.5, 0.5}, predictTolerance)

		scores, err := system.ExpectedScore([]Skill{newcomer, newcomer})
		noErr(t, err, "ExpectedScore")
		withinFloats(t, scores, []float64{0.5, 0.5}, predictTolerance)
	})
	t.Run("three equal newcomers", func(t *testing.T) {
		t.Parallel()

		scores, err := system.ExpectedScore([]Skill{newcomer, newcomer, newcomer})
		noErr(t, err, "ExpectedScore")

		if sum := scores[0] + scores[1] + scores[2]; math.Abs(sum-1) > predictTolerance {
			t.Errorf("ExpectedScore: sum %v, want 1", sum)
		}
	})
}

// TestOrdinal checks that a newcomer's ordinal of 25 minus three times 25/3 is zero.
func TestOrdinal(t *testing.T) {
	t.Parallel()

	if got := Default().Ordinal(Default().Newcomer()); got != 0 {
		t.Errorf("Ordinal: got %v, want 0", got)
	}
}
