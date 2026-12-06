// This file tests the public API of Whole-History Rating around the fit: the dataset and its rejections, the options, the days and ratings a result exposes, and the interpolation between two played days.

package whr

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

const (
	// closeEnough is the tolerance of values that follow from a definition up to rounding.
	closeEnough = 1e-9
	// unplayedDay and stranger name a day nobody played and a player nobody registered.
	unplayedDay = 13
)

// sampleGame is one game of sampleHistory.
type sampleGame struct {
	day           int
	winner, loser string
}

// sampleHistory is a small three-player history: Ada and Ben on days 0 and 4,
// Cy on days 4 and 9. Ada beats Ben twice, Ben beats Cy, Cy beats Ada.
var sampleHistory = [...]sampleGame{
	{0, "Ada", "Ben"},
	{0, "Ada", "Ben"},
	{4, "Ben", "Cy"},
	{4, "Ada", "Ben"},
	{9, "Cy", "Ada"},
	{9, "Ben", "Cy"},
}

// mustFit adds the given games to a dataset and fits them, failing the test otherwise.
func mustFit(t *testing.T, games []sampleGame, options ...Option) *Ratings[string] {
	t.Helper()

	data := NewDataset[string]()
	for _, game := range games {
		if err := data.AddGame(game.day, game.winner, game.loser); err != nil {
			t.Fatalf("AddGame(%d, %s, %s): %v", game.day, game.winner, game.loser, err)
		}
	}

	fitted, err := Fit(data, options...)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	return fitted
}

func TestDataset_AddGame(t *testing.T) {
	t.Parallel()

	t.Run("accepted", func(t *testing.T) {
		t.Parallel()

		data := NewDataset[string]()
		for _, game := range []sampleGame{{0, "Ada", "Ben"}, {7, "Ben", "Ada"}, {7, "Ada", "Ben"}} {
			if err := data.AddGame(game.day, game.winner, game.loser); err != nil {
				t.Errorf("AddGame(%d, %s, %s) = %v, want nil", game.day, game.winner, game.loser, err)
			}
		}

		if count := data.Games(); count != 3 {
			t.Errorf("Games() = %d, want 3", count)
		}
	})

	t.Run("rejected", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			name      string
			day       int
			winner    string
			loser     string
			wantedErr error
		}{
			{name: "negative day", day: -1, winner: "Zed", loser: "Ada", wantedErr: ErrNegativeDay},
			{name: "far negative day", day: -50, winner: "Zed", loser: "Ada", wantedErr: ErrNegativeDay},
			{name: "self game", day: 3, winner: "Zed", loser: "Zed", wantedErr: ErrSelfGame},
			{name: "self game on a negative day", day: -2, winner: "Zed", loser: "Zed", wantedErr: ErrNegativeDay},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				data := NewDataset[string]()
				if err := data.AddGame(0, "Ada", "Ben"); err != nil {
					t.Fatalf("AddGame(0, Ada, Ben): %v", err)
				}

				err := data.AddGame(tc.day, tc.winner, tc.loser)
				if !errors.Is(err, tc.wantedErr) {
					t.Errorf("AddGame(%d, %s, %s) = %v, want an error wrapping %v", tc.day, tc.winner, tc.loser, err, tc.wantedErr)
				}

				if count := data.Games(); count != 1 {
					t.Errorf("Games() = %d after a rejected game, want 1", count)
				}

				if players := data.Players(); !slices.Equal(players, []string{"Ada", "Ben"}) {
					t.Errorf("Players() = %v after a rejected game, want [Ada Ben]", players)
				}
			})
		}
	})
}

func TestDataset_Players(t *testing.T) {
	t.Parallel()

	data := NewDataset[string]()
	games := [...]sampleGame{{5, "Ben", "Ada"}, {2, "Ada", "Cy"}, {9, "Cy", "Ben"}, {0, "Ada", "Ben"}}
	for _, game := range games {
		if err := data.AddGame(game.day, game.winner, game.loser); err != nil {
			t.Fatalf("AddGame(%d, %s, %s): %v", game.day, game.winner, game.loser, err)
		}
	}

	want := []string{"Ben", "Ada", "Cy"}
	if players := data.Players(); !slices.Equal(players, want) {
		t.Errorf("Players() = %v, want %v in first-seen order", players, want)
	}

	players := data.Players()
	players[0] = "changed"
	if again := data.Players(); !slices.Equal(again, want) {
		t.Errorf("Players() = %v after changing the first copy, want %v", again, want)
	}

	if empty := NewDataset[int]().Players(); len(empty) != 0 {
		t.Errorf("Players() of an empty dataset = %v, want none", empty)
	}
}

func TestFit_NoGames(t *testing.T) {
	t.Parallel()

	if _, err := Fit(NewDataset[string]()); !errors.Is(err, ErrNoGames) {
		t.Errorf("Fit of an empty dataset = %v, want an error wrapping ErrNoGames", err)
	}

	var missing *Dataset[string]
	if _, err := Fit(missing); !errors.Is(err, ErrNoGames) {
		t.Errorf("Fit of a nil dataset = %v, want an error wrapping ErrNoGames", err)
	}
}

func TestFit_Options(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		option    Option
		wantedErr error
	}{
		{name: "zero drift", option: Drift(0), wantedErr: ErrInvalidOption},
		{name: "negative drift", option: Drift(-DefaultDrift), wantedErr: ErrInvalidOption},
		{name: "NaN drift", option: Drift(math.NaN()), wantedErr: ErrInvalidOption},
		{name: "infinite drift", option: Drift(math.Inf(1)), wantedErr: ErrInvalidOption},
		{name: "zero iterations", option: Iterations(0), wantedErr: ErrInvalidOption},
		{name: "negative iterations", option: Iterations(-5), wantedErr: ErrInvalidOption},
		{name: "negative prior wins", option: PriorWins(-0.5), wantedErr: ErrInvalidOption},
		{name: "NaN prior wins", option: PriorWins(math.NaN()), wantedErr: ErrInvalidOption},
		{name: "infinite prior wins", option: PriorWins(math.Inf(-1)), wantedErr: ErrInvalidOption},
		{name: "valid after valid", option: Drift(10), wantedErr: nil},
		{name: "zero prior wins", option: PriorWins(0), wantedErr: nil},
		{name: "one iteration", option: Iterations(1), wantedErr: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := NewDataset[string]()
			if err := data.AddGame(0, "Ada", "Ben"); err != nil {
				t.Fatalf("AddGame: %v", err)
			}

			fitted, err := Fit(data, tc.option)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("Fit with %s = %v, want an error wrapping %v", tc.name, err, tc.wantedErr)
			}

			if tc.wantedErr == nil && fitted == nil {
				t.Fatal("Fit returned no ratings and no error")
			}
		})
	}

	t.Run("last option wins", func(t *testing.T) {
		t.Parallel()

		mustFit(t, sampleHistory[:], Drift(0), Drift(DefaultDrift))
		mustFit(t, sampleHistory[:], Drift(DefaultDrift), Iterations(0))
	})
}

func TestRatings_Days(t *testing.T) {
	t.Parallel()

	fitted := mustFit(t, sampleHistory[:])

	cases := []struct {
		player string
		want   []int
	}{
		{player: "Ada", want: []int{0, 4, 9}},
		{player: "Ben", want: []int{0, 4, 9}},
		{player: "Cy", want: []int{4, 9}},
		{player: "Dan", want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.player, func(t *testing.T) {
			t.Parallel()

			days := fitted.Days(tc.player)
			if !slices.Equal(days, tc.want) {
				t.Fatalf("Days(%s) = %v, want %v", tc.player, days, tc.want)
			}

			if !slices.IsSorted(days) {
				t.Errorf("Days(%s) = %v is not ascending", tc.player, days)
			}
		})
	}

	days := fitted.Days("Ada")
	days[0] = 99
	if again := fitted.Days("Ada"); again[0] != 0 {
		t.Errorf("Days(Ada)[0] = %d after changing the first copy, want 0", again[0])
	}
}

func TestRatings_On(t *testing.T) {
	t.Parallel()

	fitted := mustFit(t, sampleHistory[:])

	cases := []struct {
		name   string
		player string
		day    int
		played bool
	}{
		{name: "first played day", player: "Ada", day: 0, played: true},
		{name: "middle played day", player: "Ben", day: 4, played: true},
		{name: "last played day", player: "Cy", day: 9, played: true},
		{name: "day the player did not play", player: "Cy", day: 0, played: false},
		{name: "day nobody played", player: "Ada", day: unplayedDay, played: false},
		{name: "unknown player", player: "Dan", day: 4, played: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, played := fitted.On(tc.player, tc.day)
			if played != tc.played {
				t.Fatalf("On(%s, %d) played = %t, want %t", tc.player, tc.day, played, tc.played)
			}

			if !tc.played {
				if got != (Skill{Rating: 0, Deviation: 0}) {
					t.Errorf("On(%s, %d) = %+v on an unplayed day, want the zero skill", tc.player, tc.day, got)
				}

				return
			}

			if got.Deviation <= 0 {
				t.Errorf("On(%s, %d).Deviation = %v, want it positive", tc.player, tc.day, got.Deviation)
			}
		})
	}
}

func TestRatings_At_OutsidePlayedDays(t *testing.T) {
	t.Parallel()

	fitted := mustFit(t, sampleHistory[:])

	cases := []struct {
		name   string
		player string
		day    int
		edge   int // the played day whose skill At must return
	}{
		{name: "day before the first", player: "Ada", day: -3, edge: 0},
		{name: "far before the first", player: "Cy", day: -1000, edge: 4},
		{name: "first played day", player: "Cy", day: 4, edge: 4},
		{name: "last played day", player: "Ada", day: 9, edge: 9},
		{name: "day after the last", player: "Ben", day: 15, edge: 9},
		{name: "far after the last", player: "Cy", day: 1_000_000, edge: 9},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, known := fitted.At(tc.player, tc.day)
			if !known {
				t.Fatalf("At(%s, %d) known = false, want true", tc.player, tc.day)
			}

			edge, _ := fitted.On(tc.player, tc.edge)
			if got.Rating != edge.Rating || got.Deviation != edge.Deviation {
				t.Errorf("At(%s, %d) = %+v, want the skill of day %d %+v", tc.player, tc.day, got, tc.edge, edge)
			}
		})
	}

	if _, known := fitted.At("Dan", 4); known {
		t.Error("At(Dan, 4) known = true, want false for an unknown player")
	}
}

func TestRatings_At_Interpolates(t *testing.T) {
	t.Parallel()

	// Cy plays day 4 and day 12 only: the history leaves Cy out of days 5 to 11.
	games := []sampleGame{{4, "Ada", "Cy"}, {8, "Ada", "Ben"}, {12, "Cy", "Ada"}}
	fitted := mustFit(t, games)

	days := fitted.Days("Cy")
	if !slices.Equal(days, []int{4, 12}) {
		t.Fatalf("Days(Cy) = %v, want [4 12]", days)
	}

	earlier, _ := fitted.On("Cy", 4)
	later, _ := fitted.On("Cy", 12)
	middle, known := fitted.At("Cy", 8)
	if !known {
		t.Fatal("At(Cy, 8) known = false, want true")
	}

	wantRating := (earlier.Rating + later.Rating) / 2
	if math.Abs(middle.Rating-wantRating) > closeEnough {
		t.Errorf("At(Cy, 8).Rating = %.12f, want the mean %.12f of days 4 and 12", middle.Rating, wantRating)
	}

	largerDeviation := math.Max(earlier.Deviation, later.Deviation)
	if middle.Deviation > largerDeviation {
		t.Errorf("At(Cy, 8).Deviation = %v, want at most %v", middle.Deviation, largerDeviation)
	}

	if middle.Deviation <= 0 {
		t.Errorf("At(Cy, 8).Deviation = %v, want it positive", middle.Deviation)
	}

	// Cy's two days must differ, or the mean would say nothing about the interpolation.
	if math.Abs(earlier.Rating-later.Rating) < 1 {
		t.Fatalf("Cy's ratings on days 4 and 12 are %v and %v, want them to differ by more than 1 Elo", earlier.Rating, later.Rating)
	}
}

func TestFit_Deterministic(t *testing.T) {
	t.Parallel()

	forward := mustFit(t, sampleHistory[:])
	reversedGames := slices.Clone(sampleHistory[:])
	slices.Reverse(reversedGames)
	reversed := mustFit(t, reversedGames)

	if forward.LogLikelihood() != reversed.LogLikelihood() {
		t.Errorf("LogLikelihood = %v in file order and %v in reversed order", forward.LogLikelihood(), reversed.LogLikelihood())
	}

	for _, player := range [...]string{"Ada", "Ben", "Cy"} {
		for _, day := range forward.Days(player) {
			one, _ := forward.At(player, day)
			other, _ := reversed.At(player, day)
			if one != other {
				t.Errorf("At(%s, %d) = %+v in file order and %+v in reversed order", player, day, one, other)
			}
		}
	}

	t.Run("repeated", func(t *testing.T) {
		t.Parallel()

		again := mustFit(t, sampleHistory[:])
		if again.LogLikelihood() != forward.LogLikelihood() {
			t.Errorf("LogLikelihood = %v on a second fit, want %v", again.LogLikelihood(), forward.LogLikelihood())
		}
	})
}

func TestRatings_IndependentOfDataset(t *testing.T) {
	t.Parallel()

	data := NewDataset[string]()
	for _, game := range sampleHistory {
		if err := data.AddGame(game.day, game.winner, game.loser); err != nil {
			t.Fatalf("AddGame(%d, %s, %s): %v", game.day, game.winner, game.loser, err)
		}
	}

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

	if players := fitted.Days("Eve"); players != nil {
		t.Errorf("Days(Eve) = %v, want nil: the result must not know a game added after Fit", players)
	}

	if _, played := fitted.On("Eve", 20); played {
		t.Error("On(Eve, 20) played = true, want false after the fit")
	}

	for _, game := range sampleHistory {
		got, played := fitted.On(game.winner, game.day)
		if !played || got.Deviation <= 0 {
			t.Errorf("On(%s, %d) = %+v, %t after the dataset changed", game.winner, game.day, got, played)
		}
	}

	if fitted.LogLikelihood() <= 0 {
		t.Errorf("LogLikelihood() = %v after the dataset changed, want a positive value", fitted.LogLikelihood())
	}
}

func TestWinProbability_BradleyTerry(t *testing.T) {
	t.Parallel()

	t.Run("equal skills", func(t *testing.T) {
		t.Parallel()

		for _, skill := range []Skill{{Rating: 0, Deviation: 0}, {Rating: 1500, Deviation: 200}} {
			if probability := WinProbability(skill, skill); probability != 0.5 {
				t.Errorf("WinProbability(%+v, %+v) = %v, want 0.5", skill, skill, probability)
			}
		}
	})

	t.Run("both orders sum to one", func(t *testing.T) {
		t.Parallel()

		fitted := mustFit(t, sampleHistory[:])
		winner, _ := fitted.On("Ada", 9)
		loser, _ := fitted.On("Cy", 9)

		probability := WinProbability(winner, loser)
		reverse := WinProbability(loser, winner)
		if sum := probability + reverse; math.Abs(sum-1) > closeEnough {
			t.Errorf("WinProbability(Ada, Cy) + WinProbability(Cy, Ada) = %.12f, want 1", sum)
		}

		if winner.Rating <= loser.Rating {
			t.Fatalf("Ada's rating %v is not above Cy's %v; the next check needs a stronger winner", winner.Rating, loser.Rating)
		}

		if probability <= 0.5 || probability >= 1 {
			t.Errorf("WinProbability(Ada, Cy) = %v, want it strictly between 0.5 and 1", probability)
		}
	})

	t.Run("400 Elo apart", func(t *testing.T) {
		t.Parallel()

		stronger := Skill{Rating: 400, Deviation: 0}
		weaker := Skill{Rating: 0, Deviation: 0}
		if probability := WinProbability(stronger, weaker); math.Abs(probability-10.0/11) > closeEnough {
			t.Errorf("WinProbability(400, 0) = %v, want 10/11: a tenfold gamma", probability)
		}

		if probability := WinProbability(weaker, stronger); math.Abs(probability-1.0/11) > closeEnough {
			t.Errorf("WinProbability(0, 400) = %v, want 1/11", probability)
		}
	})
}

func TestSkill_Interfaces(t *testing.T) {
	t.Parallel()

	skill := Skill{Rating: 1234.5, Deviation: 67.8}

	var point rating.Skill = skill
	if point.Score() != skill.Rating {
		t.Errorf("Score() = %v, want the rating %v", point.Score(), skill.Rating)
	}

	var uncertain rating.Uncertain = skill
	if uncertain.Uncertainty() != skill.Deviation {
		t.Errorf("Uncertainty() = %v, want the deviation %v", uncertain.Uncertainty(), skill.Deviation)
	}

	fitted := mustFit(t, sampleHistory[:])
	for _, player := range [...]string{"Ada", "Ben", "Cy"} {
		for _, day := range fitted.Days(player) {
			got, _ := fitted.At(player, day)
			var asUncertain rating.Uncertain = got
			if asUncertain.Score() != got.Rating || asUncertain.Uncertainty() != got.Deviation {
				t.Errorf("At(%s, %d) through the interfaces gives %v and %v, want %v and %v",
					player, day, asUncertain.Score(), asUncertain.Uncertainty(), got.Rating, got.Deviation)
			}
		}
	}
}

func TestFit_SoleWinner(t *testing.T) {
	t.Parallel()

	const wins = 10

	games := make([]sampleGame, 0, wins)
	for win := range wins {
		games = append(games, sampleGame{day: win * 3, winner: "Ada", loser: "Ben"})
	}

	fitted := mustFit(t, games)

	lastDay := (wins - 1) * 3
	winner, winnerPlayed := fitted.On("Ada", lastDay)
	loser, loserPlayed := fitted.On("Ben", lastDay)
	if !winnerPlayed || !loserPlayed {
		t.Fatalf("On(Ada or Ben, %d) played = %t and %t, want true", lastDay, winnerPlayed, loserPlayed)
	}

	if winner.Rating <= loser.Rating {
		t.Errorf("on day %d Ada's rating is %v and Ben's is %v, want Ada's above Ben's", lastDay, winner.Rating, loser.Rating)
	}

	if winner.Deviation <= 0 || loser.Deviation <= 0 {
		t.Errorf("deviations on day %d are %v and %v, want both positive", lastDay, winner.Deviation, loser.Deviation)
	}

	if logLikelihood := fitted.LogLikelihood(); !(logLikelihood > 0) {
		t.Errorf("LogLikelihood = %v, want it positive: the ratings explain the games better than equal ones", logLikelihood)
	}

	t.Logf("day %d: Ada %+v, Ben %+v, log-likelihood %v", lastDay, winner, loser, fitted.LogLikelihood())
}
