// This file tests the properties of a Whole-History Rating result: the interpolation between two played days, the independence of the entry order, determinism and the win probability.

package whr

import (
	"math"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// rounding is the tolerance of a value that follows from a definition up to float rounding.
const rounding = 1e-9

func TestRatings_At_Interpolates(t *testing.T) {
	t.Parallel()

	// Cy plays days 4 and 12 only; day 8 is exactly in the middle.
	fitted := runFit(t, []game{{4, "Ada", "Cy"}, {8, "Ada", "Ben"}, {12, "Cy", "Ada"}})
	if days := fitted.Days("Cy"); !slices.Equal(days, []int{4, 12}) {
		t.Fatalf("Days(Cy) = %v, want [4 12]", days)
	}

	earlier, _ := fitted.On("Cy", 4)
	later, _ := fitted.On("Cy", 12)

	middle, known := fitted.At("Cy", 8)
	if !known {
		t.Fatal("At(Cy, 8) known = false, want true")
	}

	if math.Abs(earlier.Rating-later.Rating) < 1 {
		t.Fatalf("Cy's ratings on days 4 and 12 are %v and %v, want them more than 1 Elo apart",
			earlier.Rating, later.Rating)
	}

	if want := (earlier.Rating + later.Rating) / 2; math.Abs(middle.Rating-want) > rounding {
		t.Errorf("At(Cy, 8).Rating = %.12f, want the mean %.12f of days 4 and 12", middle.Rating, want)
	}

	if middle.Deviation <= 0 || middle.Deviation > math.Max(earlier.Deviation, later.Deviation) {
		t.Errorf("At(Cy, 8).Deviation = %v, want it positive and at most max(%v, %v)",
			middle.Deviation, earlier.Deviation, later.Deviation)
	}
}

func TestFit_Deterministic(t *testing.T) {
	t.Parallel()

	// snapshot lists the log-likelihood, then every rating and deviation of every played day.
	snapshot := func(fitted *Ratings[string]) []float64 {
		values := []float64{fitted.LogLikelihood()}
		for _, player := range players {
			for _, day := range fitted.Days(player) {
				skill, _ := fitted.On(player, day)
				values = append(values, skill.Rating, skill.Deviation)
			}
		}

		return values
	}

	want := snapshot(runFit(t, sampleHistory[:]))

	reversedGames := slices.Clone(sampleHistory[:])
	slices.Reverse(reversedGames)

	if got := snapshot(runFit(t, reversedGames)); !slices.Equal(got, want) {
		t.Errorf("a history added in reversed order gives %v, want %v", got, want)
	}

	t.Run("repeated", func(t *testing.T) {
		t.Parallel()

		if got := snapshot(runFit(t, sampleHistory[:])); !slices.Equal(got, want) {
			t.Errorf("a second fit gives %v, want %v", got, want)
		}
	})

	t.Run("dataset changed after Fit", func(t *testing.T) {
		t.Parallel()

		data := record(t, sampleHistory[:])

		fitted, err := Fit(data)
		if err != nil {
			t.Fatalf("Fit: %v", err)
		}

		if err := data.AddGame(20, "Eve", "Ada"); err != nil {
			t.Fatalf("AddGame(20, Eve, Ada): %v", err)
		}

		if count := data.Games(); count != len(sampleHistory)+1 {
			t.Errorf("Games() = %d after one more game, want %d", count, len(sampleHistory)+1)
		}

		if days := fitted.Days("Eve"); days != nil {
			t.Errorf("Days(Eve) = %v after adding Eve following Fit, want nil", days)
		}

		if got := snapshot(fitted); !slices.Equal(got, want) {
			t.Errorf("a game added to the dataset after Fit changes the result to %v, want %v", got, want)
		}
	})
}

func TestWinProbability_BradleyTerry(t *testing.T) {
	t.Parallel()

	t.Run("equal skills", func(t *testing.T) {
		t.Parallel()

		for _, skill := range []Skill{{Rating: 0, Deviation: 0}, {Rating: 1500, Deviation: 200}, {Rating: -40, Deviation: 50}} {
			if probability := WinProbability(skill, skill); probability != 0.5 {
				t.Errorf("WinProbability(%+v, %+v) = %v, want 0.5", skill, skill, probability)
			}
		}
	})

	t.Run("400 Elo apart", func(t *testing.T) {
		t.Parallel()

		stronger := Skill{Rating: 400, Deviation: 0}

		weaker := Skill{Rating: 0, Deviation: 0}
		if probability := WinProbability(stronger, weaker); math.Abs(probability-10.0/11) > rounding {
			t.Errorf("WinProbability(400, 0) = %v, want 10/11: a tenfold gamma", probability)
		}

		if probability := WinProbability(weaker, stronger); math.Abs(probability-1.0/11) > rounding {
			t.Errorf("WinProbability(0, 400) = %v, want 1/11", probability)
		}
	})

	t.Run("fitted skills", func(t *testing.T) {
		t.Parallel()

		fitted := runFit(t, sampleHistory[:])
		winner, _ := fitted.On("Ada", 9)

		loser, _ := fitted.On("Ben", 9)
		if winner.Rating <= loser.Rating {
			t.Fatalf("Ada's rating %v is not above Ben's %v", winner.Rating, loser.Rating)
		}

		probability := WinProbability(winner, loser)
		if reverse := WinProbability(loser, winner); math.Abs(probability+reverse-1) > rounding {
			t.Errorf("WinProbability(Ada, Ben) + WinProbability(Ben, Ada) = %.12f, want 1",
				probability+reverse)
		}

		if probability <= 0.5 || probability >= 1 {
			t.Errorf("WinProbability(Ada, Ben) = %v, want it strictly between 0.5 and 1", probability)
		}
	})
}

func TestFit_SoleWinner(t *testing.T) {
	t.Parallel()

	const wins, daysBetween = 10, 3

	games := make([]game, 0, wins)
	for win := range wins {
		games = append(games, game{day: win * daysBetween, winner: "Ada", loser: "Ben"})
	}

	fitted := runFit(t, games)
	lastDay := (wins - 1) * daysBetween

	winner, winnerPlayed := fitted.On("Ada", lastDay)

	loser, loserPlayed := fitted.On("Ben", lastDay)
	if !winnerPlayed || !loserPlayed {
		t.Fatalf("On(Ada or Ben, %d) played = %t and %t, want true", lastDay, winnerPlayed, loserPlayed)
	}

	if winner.Rating <= loser.Rating {
		t.Errorf("on day %d Ada's rating is %v and Ben's is %v, want Ada's above Ben's",
			lastDay, winner.Rating, loser.Rating)
	}

	if winner.Deviation <= 0 || loser.Deviation <= 0 {
		t.Errorf("deviations on day %d are %v and %v, want both positive", lastDay, winner.Deviation, loser.Deviation)
	}

	if logLikelihood := fitted.LogLikelihood(); !(logLikelihood > 0) {
		t.Errorf("LogLikelihood = %v, want it positive: the fitted ratings beat equal ones",
			logLikelihood)
	}
}

func TestSkill_Interfaces(t *testing.T) {
	t.Parallel()

	skill, played := runFit(t, sampleHistory[:]).On("Cy", 9)
	if !played {
		t.Fatal("On(Cy, 9) played = false, want true")
	}

	var point rating.Skill = skill
	if point.Score() != skill.Rating {
		t.Errorf("Score() = %v, want the rating %v", point.Score(), skill.Rating)
	}

	var uncertain rating.Uncertain = skill
	if uncertain.Uncertainty() != skill.Deviation {
		t.Errorf("Uncertainty() = %v, want the deviation %v", uncertain.Uncertainty(), skill.Deviation)
	}
}
