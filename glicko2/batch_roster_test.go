// This file tests the roster of the batched rating period of Glicko-2: the priors map a key keeps, the newcomer a missing key rates from, and the idle shapes of a quiet period.

package glicko2

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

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
