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
	// unplayedDay is a day nobody plays in sampleHistory.
	unplayedDay = 13
	// stranger is a player nobody registers.
	stranger = "Dan"
)

// game is one recorded game of a history.
type game struct {
	day           int
	winner, loser string
}

// sampleHistory is a small history: Ada and Ben play on days 0, 4 and 9, Cy on
// days 4 and 9. Ada beats Ben three times, Ben beats Cy twice, Cy beats Ada.
var sampleHistory = [...]game{
	{0, "Ada", "Ben"},
	{0, "Ada", "Ben"},
	{4, "Ben", "Cy"},
	{4, "Ada", "Ben"},
	{9, "Cy", "Ada"},
	{9, "Ben", "Cy"},
}

// players lists the players of sampleHistory.
var players = [...]string{"Ada", "Ben", "Cy"}

// record adds the games to a new dataset and fails the test on a rejection.
func record(t *testing.T, games []game) *Dataset[string] {
	t.Helper()

	data := NewDataset[string]()
	for _, match := range games {
		if err := data.AddGame(match.day, match.winner, match.loser); err != nil {
			t.Fatalf("AddGame(%d, %s, %s): %v", match.day, match.winner, match.loser, err)
		}
	}

	return data
}

// fit records the games and fits them, failing the test on an error.
func fit(t *testing.T, games []game, options ...Option) *Ratings[string] {
	t.Helper()

	fitted, err := Fit(record(t, games), options...)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	return fitted
}

func TestDataset_AddGame(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		day       int
		winner    string
		loser     string
		wantedErr error // nil for an accepted game
	}{
		{name: "day zero", day: 0, winner: "Ada", loser: "Ben"},
		{name: "same players reversed", day: 7, winner: "Ben", loser: "Ada"},
		{name: "negative day", day: -1, winner: "Ada", loser: "Ben", wantedErr: ErrNegativeDay},
		{name: "far negative day", day: -50, winner: "Ada", loser: "Ben", wantedErr: ErrNegativeDay},
		{name: "self game", day: 3, winner: "Ada", loser: "Ada", wantedErr: ErrSelfGame},
		{name: "self game on a negative day", day: -2, winner: "Ada", loser: "Ada", wantedErr: ErrNegativeDay},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := NewDataset[string]()

			err := data.AddGame(tc.day, tc.winner, tc.loser)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("AddGame(%d, %s, %s) = %v, want an error wrapping %v", tc.day, tc.winner, tc.loser, err, tc.wantedErr)
			}

			if tc.wantedErr != nil {
				if count := data.Games(); count != 0 {
					t.Errorf("Games() = %d after a rejected game, want 0", count)
				}

				if listed := data.Players(); len(listed) != 0 {
					t.Errorf("Players() = %v after a rejected game, want none", listed)
				}

				return
			}

			if err := data.AddGame(0, "Ada", "Ada"); err != nil {
				t.Fatalf("AddGame(0, Ada, Ada): %v", err)
			}

			if count := data.Games(); count != 1 {
				t.Errorf("Games() = %d after one accepted and one rejected game, want 1", count)
			}
		})
	}
}

func TestDataset_Players(t *testing.T) {
	t.Parallel()

	data := record(t, []game{{5, "Ben", "Ada"}, {2, "Ada", "Cy"}, {9, "Cy", "Ben"}, {0, "Ada", "Ben"}})

	want := []string{"Ben", "Ada", "Cy"}
	listed := data.Players()
	if !slices.Equal(listed, want) {
		t.Fatalf("Players() = %v, want %v in first-seen order", listed, want)
	}

	if count := data.Games(); count != 4 {
		t.Errorf("Games() = %d, want 4", count)
	}

	listed[0] = "changed"
	if again := data.Players(); !slices.Equal(again, want) {
		t.Errorf("Players() = %v after changing the first copy, want %v", again, want)
	}
}

func TestFit_NoGames(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		data *Dataset[string]
	}{{name: "empty", data: NewDataset[string]()}, {name: "nil", data: nil}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := Fit(tc.data); !errors.Is(err, ErrNoGames) {
				t.Errorf("Fit of an %s dataset = %v, want an error wrapping ErrNoGames", tc.name, err)
			}
		})
	}
}

func TestFit_Options(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		option    Option
		wantedErr error // nil for a usable value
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
		{name: "small drift", option: Drift(10)},
		{name: "zero prior wins", option: PriorWins(0)},
		{name: "one iteration", option: Iterations(1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fitted, err := Fit(record(t, sampleHistory[:]), tc.option)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("Fit with %s = %v, want an error wrapping %v", tc.name, err, tc.wantedErr)
			}

			if tc.wantedErr == nil && fitted == nil {
				t.Fatal("Fit returned no ratings and no error")
			}
		})
	}
}

func TestRatings_Days(t *testing.T) {
	t.Parallel()

	fitted := fit(t, sampleHistory[:])

	cases := []struct {
		player string
		want   []int
	}{
		{player: "Ada", want: []int{0, 4, 9}},
		{player: "Ben", want: []int{0, 4, 9}},
		{player: "Cy", want: []int{4, 9}},
		{player: stranger, want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.player, func(t *testing.T) {
			t.Parallel()

			days := fitted.Days(tc.player)
			if !slices.Equal(days, tc.want) || !slices.IsSorted(days) {
				t.Fatalf("Days(%s) = %v, want %v ascending", tc.player, days, tc.want)
			}

			if len(days) > 0 {
				days[0] = unplayedDay
				if first := fitted.Days(tc.player)[0]; first == unplayedDay {
					t.Errorf("Days(%s) shares its memory with the result", tc.player)
				}
			}
		})
	}
}

func TestRatings_On(t *testing.T) {
	t.Parallel()

	fitted := fit(t, sampleHistory[:])

	cases := []struct {
		name   string
		player string
		day    int
		played bool
	}{
		{name: "first played day", player: "Ada", day: 0, played: true},
		{name: "middle played day", player: "Ben", day: 4, played: true},
		{name: "last played day", player: "Cy", day: 9, played: true},
		{name: "day the player did not play", player: "Cy", day: 0},
		{name: "day nobody played", player: "Ada", day: unplayedDay},
		{name: "unknown player", player: stranger, day: 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, played := fitted.On(tc.player, tc.day)
			if played != tc.played {
				t.Fatalf("On(%s, %d) played = %t, want %t", tc.player, tc.day, played, tc.played)
			}

			if tc.played {
				if got.Deviation <= 0 {
					t.Errorf("On(%s, %d).Deviation = %v, want it positive", tc.player, tc.day, got.Deviation)
				}

				return
			}

			if got != (Skill{Rating: 0, Deviation: 0}) {
				t.Errorf("On(%s, %d) = %+v on an unplayed day, want the zero skill", tc.player, tc.day, got)
			}
		})
	}
}

func TestRatings_At_OutsidePlayedDays(t *testing.T) {
	t.Parallel()

	fitted := fit(t, sampleHistory[:])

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

	if _, known := fitted.At(stranger, 4); known {
		t.Error("At(Dan, 4) known = true, want false for an unknown player")
	}
}

func TestSkill_Interfaces(t *testing.T) {
	t.Parallel()

	skill, played := fit(t, sampleHistory[:]).On("Cy", 9)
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
