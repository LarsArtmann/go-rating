// This file tests what the batched rating period of Glicko-2 guarantees: the paper's example through the keyed shape, the newcomer and idle rules of the roster, and generated periods rated the way a caller without RatePeriods would rate them.

package glicko2

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strconv"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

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

	// ExampleDefault's printed line, the paper's numbers to two decimals.
	const examplePrint = "rating 1563.56, deviation 175.40, volatility 0.06"

	printed := fmt.Sprintf("rating %.2f, deviation %.2f, volatility %.2f",
		got["anna"].Rating, got["anna"].Deviation, got["anna"].Volatility)
	if printed != examplePrint {
		t.Errorf("anna prints %q, want ExampleDefault's %q", printed, examplePrint)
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

// TestRatePeriods_Roster checks the priors map of RatePeriods: a key the map
// holds keeps the skill stored there, a key it lacks rates from the
// newcomer, and a key without a game idles one period.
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

		if got["anna"] != wantAnna || got["bela"] != wantBela {
			t.Errorf("RatePeriods() = %v, want anna %v and bela %v", got, wantAnna, wantBela)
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
}

// TestRatePeriods_QuietRoster checks the quiet shapes of RatePeriods: no
// games idle the whole roster through Idle, a nil priors map makes every
// player a newcomer and an empty roster comes back empty.
func TestRatePeriods_QuietRoster(t *testing.T) {
	t.Parallel()

	system := Default()
	comer := system.Newcomer()
	other := Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}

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
