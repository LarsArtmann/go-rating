// This file tests the keyed rating period of Glicko-2: the two sides of one game, the newcomer and the idle rules, the rejections, the definition against RatePeriod and Idle on a generated period, and the paper's example through the keyed shape.

package glicko2

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestRatePeriods_OneGame checks that one keyed game returns both sides and
// matches Duel's two one-game periods.
func TestRatePeriods_OneGame(t *testing.T) {
	t.Parallel()

	system := Default()
	comer := system.Newcomer()

	got, err := RatePeriods(system, map[string]Skill{"anna": comer, "bela": comer},
		[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: rating.Win}})
	if err != nil {
		t.Fatalf("RatePeriods: %v", err)
	}

	winner, loser, err := system.Duel(comer, comer, rating.Win)
	if err != nil {
		t.Fatalf("Duel: %v", err)
	}

	if got["anna"] != winner {
		t.Errorf("anna = %v, want Duel's winner %v", got["anna"], winner)
	}

	if got["bela"] != loser {
		t.Errorf("bela = %v, want Duel's loser %v", got["bela"], loser)
	}
}

// TestRatePeriods_Roster checks how RatePeriods builds its roster: the
// newcomer for a key the priors map lacks, Idle for a key without a game,
// and an empty or nil priors map.
func TestRatePeriods_Roster(t *testing.T) {
	t.Parallel()

	system := Default()
	comer := system.Newcomer()
	other := Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}

	t.Run("a key missing from priors rates from the newcomer", func(t *testing.T) {
		t.Parallel()

		got, err := RatePeriods(system, map[string]Skill{"anna": other},
			[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: rating.Win}})
		if err != nil {
			t.Fatalf("RatePeriods: %v", err)
		}

		wantAnna, err := system.RatePeriod(other, Game{Opponent: comer, Outcome: rating.Win})
		if err != nil {
			t.Fatalf("RatePeriod of anna: %v", err)
		}

		wantBela, err := system.RatePeriod(comer, Game{Opponent: other, Outcome: rating.Loss})
		if err != nil {
			t.Fatalf("RatePeriod of bela: %v", err)
		}

		if got["anna"] != wantAnna {
			t.Errorf("anna = %v, want the newcomer's period %v", got["anna"], wantAnna)
		}

		if got["bela"] != wantBela {
			t.Errorf("bela = %v, want the newcomer's period %v", got["bela"], wantBela)
		}
	})
	t.Run("a priors key without a game idles", func(t *testing.T) {
		t.Parallel()

		idler := Skill{Rating: 1600, Deviation: 120, Volatility: 0.05}

		got, err := RatePeriods(system, map[string]Skill{"anna": other, "cara": idler},
			[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: rating.Win}})
		if err != nil {
			t.Fatalf("RatePeriods: %v", err)
		}

		want, err := system.Idle(idler, 1)
		if err != nil {
			t.Fatalf("Idle: %v", err)
		}

		if got["cara"] != want {
			t.Errorf("cara = %v, want the idle skill %v", got["cara"], want)
		}
	})
	t.Run("no games idle the whole roster", func(t *testing.T) {
		t.Parallel()

		priors := map[string]Skill{"anna": other, "bela": comer}

		got, err := RatePeriods(system, priors, nil)
		if err != nil {
			t.Fatalf("RatePeriods: %v", err)
		}

		want, err := system.Idle(other, 1)
		if err != nil {
			t.Fatalf("Idle: %v", err)
		}

		if len(got) != len(priors) || got["anna"] != want {
			t.Errorf("RatePeriods() = %v, want the whole roster idle at %v", got, want)
		}
	})
	t.Run("a nil priors map makes every player a newcomer", func(t *testing.T) {
		t.Parallel()

		got, err := RatePeriods[string](system, nil,
			[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: rating.Win}})
		if err != nil {
			t.Fatalf("RatePeriods: %v", err)
		}

		want, err := system.RatePeriod(comer, Game{Opponent: comer, Outcome: rating.Win})
		if err != nil {
			t.Fatalf("RatePeriod: %v", err)
		}

		if got["anna"] != want {
			t.Errorf("anna = %v, want the newcomer's period %v", got["anna"], want)
		}
	})
	t.Run("a nil priors map and no games return an empty roster", func(t *testing.T) {
		t.Parallel()

		got, err := RatePeriods[string](system, nil, nil)
		if err != nil {
			t.Fatalf("RatePeriods: %v", err)
		}

		if len(got) != 0 {
			t.Errorf("RatePeriods() = %v, want an empty roster", got)
		}
	})
}

// batchCase is one RatePeriods rejection over string keys: the call and the
// expected sentinel error.
type batchCase struct {
	name      string
	call      func() (map[string]Skill, error)
	wantError error
}

// TestRatePeriods_Rejects checks every rule RatePeriods enforces, the first
// rejected game reported in input order.
func TestRatePeriods_Rejects(t *testing.T) {
	t.Parallel()

	for _, tc := range batchRejectCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.call()
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("RatePeriods() error = %v, want %v", err, tc.wantError)
			}

			if got != nil {
				t.Errorf("RatePeriods() roster = %v, want nil", got)
			}
		})
	}
}

// batchRejectCases lists one case per rule RatePeriods enforces, the
// rejections of the unkeyed period restated on the keyed shape.
func batchRejectCases() []batchCase {
	system := Default()
	comer := system.Newcomer()

	play := func(priors map[string]Skill, games ...PeriodGame[string]) func() (map[string]Skill, error) {
		return func() (map[string]Skill, error) { return RatePeriods(system, priors, games) }
	}

	bad := Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}

	return []batchCase{
		{
			"zero value",
			func() (map[string]Skill, error) {
				return RatePeriods(new(Glicko2), map[string]Skill{"anna": comer},
					[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: rating.Win}})
			},
			ErrInvalidOption,
		},
		{
			"nil system",
			func() (map[string]Skill, error) {
				var missing *Glicko2

				return RatePeriods[string](missing, nil, nil)
			},
			ErrInvalidOption,
		},
		{"NaN prior rating", play(map[string]Skill{"anna": bad, "bela": comer},
			PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}), rating.ErrInvalidSkill},
		{
			"zero prior deviation",
			play(map[string]Skill{"anna": {Rating: 1500, Deviation: 0, Volatility: 0.06}, "bela": comer},
				PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}),
			rating.ErrInvalidSkill,
		},
		{"NaN opponent prior rating", play(map[string]Skill{"anna": comer, "bela": bad},
			PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}), rating.ErrInvalidSkill},
		{
			"infinite prior deviation",
			play(map[string]Skill{"anna": {Rating: 1500, Deviation: math.Inf(1), Volatility: 0.06}, "bela": comer},
				PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}),
			rating.ErrInvalidSkill,
		},
		{
			"unsupported outcome value 9",
			play(map[string]Skill{"anna": comer, "bela": comer},
				PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Outcome(9)}),
			rating.ErrUnsupported,
		},
		{
			"self game",
			play(map[string]Skill{"anna": comer},
				PeriodGame[string]{Player: "anna", Opponent: "anna", Outcome: rating.Win}),
			ErrSelfGame,
		},
		{
			"the first rejected game is the one reported",
			func() (map[string]Skill, error) {
				_, err := RatePeriods(system, map[string]Skill{"anna": comer},
					[]PeriodGame[string]{
						{Player: "anna", Opponent: "bela", Outcome: rating.Outcome(9)},
						{Player: "anna", Opponent: "anna", Outcome: rating.Win},
					})

				return nil, err
			},
			rating.ErrUnsupported,
		},
		{
			"a period result beyond the float64 range",
			play(map[string]Skill{
				"anna": {Rating: 1500, Deviation: 350, Volatility: 1e155},
				"bela": {Rating: 135000, Deviation: 131.25, Volatility: 0.02},
			}, PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}),
			ErrNoConvergence,
		},
	}
}

// TestRatePeriods_RejectsKeys checks the rules on the keys themselves: a NaN
// key in the priors or in a game and a self-game of a valid key.
func TestRatePeriods_RejectsKeys(t *testing.T) {
	t.Parallel()

	system := Default()
	play := func(games ...PeriodGame[float64]) func() (map[float64]Skill, error) {
		return func() (map[float64]Skill, error) {
			return RatePeriods(system, map[float64]Skill{2: system.Newcomer()}, games)
		}
	}

	cases := []struct {
		name      string
		call      func() (map[float64]Skill, error)
		wantError error
	}{
		{"NaN player key", play(PeriodGame[float64]{Player: math.NaN(), Opponent: 2, Outcome: rating.Win}), rating.ErrInvalidKey},
		{"NaN opponent key", play(PeriodGame[float64]{Player: 2, Opponent: math.NaN(), Outcome: rating.Win}), rating.ErrInvalidKey},
		{
			"NaN priors key",
			func() (map[float64]Skill, error) {
				return RatePeriods(system, map[float64]Skill{math.NaN(): system.Newcomer()}, nil)
			},
			rating.ErrInvalidKey,
		},
		{"self game of a valid key", play(PeriodGame[float64]{Player: 2, Opponent: 2, Outcome: rating.Win}), ErrSelfGame},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.call()
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("RatePeriods() error = %v, want %v", err, tc.wantError)
			}

			if got != nil {
				t.Errorf("RatePeriods() roster = %v, want nil", got)
			}
		})
	}
}

// TestRatePeriods_InputOrder checks that the reported game is the first one
// the slice cannot rate, whatever comes behind it.
func TestRatePeriods_InputOrder(t *testing.T) {
	t.Parallel()

	system := Default()
	comer := system.Newcomer()

	_, err := RatePeriods(system, map[string]Skill{"anna": comer}, []PeriodGame[string]{
		{Player: "anna", Opponent: "anna", Outcome: rating.Win},
		{Player: "anna", Opponent: "bela", Outcome: rating.Outcome(9)},
	})
	if !errors.Is(err, ErrSelfGame) {
		t.Fatalf("RatePeriods() error = %v, want %v", err, ErrSelfGame)
	}

	if !strings.Contains(err.Error(), "game 0") {
		t.Errorf("RatePeriods() error = %q, want it to name game 0", err.Error())
	}
}

// TestRatePeriods_GlickmanExample checks the batched shape over the paper's
// example priors: anna, the paper's player, reproduces the printed result of
// ExampleDefault, and her one opponent the opposite period.
func TestRatePeriods_GlickmanExample(t *testing.T) {
	t.Parallel()

	system := Default()
	priors := map[string]Skill{"anna": examplePlayer, "bela": exampleGames[0].Opponent}

	got, err := RatePeriods(system, priors,
		[]PeriodGame[string]{{Player: "anna", Opponent: "bela", Outcome: exampleGames[0].Outcome}})
	if err != nil {
		t.Fatalf("RatePeriods: %v", err)
	}

	want, err := system.RatePeriod(examplePlayer, exampleGames[0])
	if err != nil {
		t.Fatalf("RatePeriod: %v", err)
	}

	if got["anna"] != want {
		t.Errorf("anna = %v, want RatePeriod's %v", got["anna"], want)
	}

	printed := fmt.Sprintf("rating %.2f, deviation %.2f, volatility %.2f",
		got["anna"].Rating, got["anna"].Deviation, got["anna"].Volatility)
	if printed != "rating 1563.56, deviation 175.40, volatility 0.06" {
		t.Errorf("anna prints %q, want ExampleDefault's %q", printed, "rating 1563.56, deviation 175.40, volatility 0.06")
	}
}

// TestRatePeriods_MatchesHandBuiltPeriods checks the definition RatePeriods
// implements on generated periods: every key equals a hand-built RatePeriod
// call on the end-of-period priors, a key without a game equals Idle, the
// inputs come out unchanged and two calls return the same roster.
func TestRatePeriods_MatchesHandBuiltPeriods(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 5; seed++ {
		t.Run("seed "+strconv.FormatInt(seed, 10), func(t *testing.T) {
			t.Parallel()

			system := Default()
			priors, games := generatedPeriod(seed)
			want := handBuiltPosteriors(t, system, priors, games)

			got, err := RatePeriods(system, priors, games)
			if err != nil {
				t.Fatalf("RatePeriods: %v", err)
			}

			if len(got) != len(want) {
				t.Fatalf("RatePeriods returned %d keys, want %d", len(got), len(want))
			}

			for key, posterior := range want {
				if got[key] != posterior {
					t.Errorf("the posterior of %q is %v, want the hand-built %v", key, got[key], posterior)
				}
			}

			again, err := RatePeriods(system, priors, games)
			if err != nil {
				t.Fatalf("the second RatePeriods: %v", err)
			}

			if !maps.Equal(got, again) {
				t.Errorf("two calls disagree: %v and %v", got, again)
			}

			freshPriors, freshGames := generatedPeriod(seed)
			if !maps.Equal(priors, freshPriors) || !slices.Equal(games, freshGames) {
				t.Errorf("RatePeriods changed its inputs: priors %v, games %v", priors, games)
			}
		})
	}
}

// generatedPeriod builds a rating period from a seeded generator: the priors
// of three keys, eight games among four other keys, so one priors key idles
// and three keys rate from the newcomer.
func generatedPeriod(seed int64) (map[string]Skill, []PeriodGame[string]) {
	rng := rand.New(rand.NewSource(seed))

	skill := func() Skill {
		return Skill{
			Rating:     1000 + 1000*rng.Float64(),
			Deviation:  30 + 300*rng.Float64(),
			Volatility: 0.03 + 0.07*rng.Float64(),
		}
	}

	priors := map[string]Skill{"a": skill(), "b": skill(), "c": skill()}

	players := []string{"b", "c", "d", "e"}
	games := make([]PeriodGame[string], 8)

	for index := range games {
		left := rng.Intn(len(players))

		right := rng.Intn(len(players) - 1)
		if right >= left {
			right++
		}

		games[index] = PeriodGame[string]{Player: players[left], Opponent: players[right], Outcome: rating.Outcome(rng.Intn(3))}
	}

	return priors, games
}

// handBuiltPosteriors rates the period the way a caller without RatePeriods
// would: one Game list per playing key built from the priors, both sides of
// every game in it, one RatePeriod call per playing key and Idle for a key
// without games.
func handBuiltPosteriors(t *testing.T, system *Glicko2, priors map[string]Skill, games []PeriodGame[string]) map[string]Skill {
	t.Helper()

	roster := maps.Clone(priors)

	for _, game := range games {
		for _, key := range []string{game.Player, game.Opponent} {
			if _, known := roster[key]; !known {
				roster[key] = system.Newcomer()
			}
		}
	}

	want := make(map[string]Skill, len(roster))

	for key, prior := range roster {
		var played []Game

		for _, game := range games {
			switch {
			case game.Player == key:
				opponent := system.Newcomer()
				if other, known := priors[game.Opponent]; known {
					opponent = other
				}

				played = append(played, Game{Opponent: opponent, Outcome: game.Outcome})
			case game.Opponent == key:
				opponent := system.Newcomer()
				if other, known := priors[game.Player]; known {
					opponent = other
				}

				played = append(played, Game{Opponent: opponent, Outcome: game.Outcome.Opposite()})
			}
		}

		skill, err := posteriorOf(system, prior, played)
		if err != nil {
			t.Fatalf("the hand-built period of %q: %v", key, err)
		}

		want[key] = skill
	}

	return want
}

// posteriorOf returns one hand-built posterior: RatePeriod for a key with
// games and Idle for one without.
func posteriorOf(system *Glicko2, prior Skill, played []Game) (Skill, error) {
	if len(played) == 0 {
		return system.Idle(prior, 1)
	}

	return system.RatePeriod(prior, played...)
}
