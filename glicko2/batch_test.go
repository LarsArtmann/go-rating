// This file tests the keyed rating period of Glicko-2: the two sides of one game, and every rule RatePeriods enforces, from the system and its skills to the keys, the outcomes and the input order.

package glicko2

import (
	"errors"
	"math"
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
		{
			"NaN player key",
			play(PeriodGame[float64]{Player: math.NaN(), Opponent: 2, Outcome: rating.Win}),
			rating.ErrInvalidKey,
		},
		{
			"NaN opponent key",
			play(PeriodGame[float64]{Player: 2, Opponent: math.NaN(), Outcome: rating.Win}),
			rating.ErrInvalidKey,
		},
		{
			"NaN priors key",
			func() (map[float64]Skill, error) {
				return RatePeriods(system, map[float64]Skill{math.NaN(): system.Newcomer()}, nil)
			},
			rating.ErrInvalidKey,
		},
		{
			"self game of a valid key",
			play(PeriodGame[float64]{Player: 2, Opponent: 2, Outcome: rating.Win}),
			ErrSelfGame,
		},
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
