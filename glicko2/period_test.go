// This file tests the rating period of Glicko-2: the rejections of RatePeriod and of Idle, and a period without an informative game.

package glicko2

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// periodCase is one RatePeriod rejection: the system, the player, the games and the expected sentinel error.
type periodCase struct {
	name      string
	system    *Glicko2
	player    Skill
	games     []Game
	wantError error
}

// TestRatePeriod_Rejects checks every rule RatePeriod enforces.
func TestRatePeriod_Rejects(t *testing.T) {
	t.Parallel()

	for _, tc := range rejectCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.system.RatePeriod(tc.player, tc.games...)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("RatePeriod() error = %v, want %v", err, tc.wantError)
			}

			if got != (Skill{}) {
				t.Errorf("RatePeriod() skill = %v, want the zero value", got)
			}
		})
	}
}

// rejectCases lists one case per rule RatePeriod enforces.
func rejectCases() []periodCase {
	comer := Default().Newcomer()
	system := Default()
	win := Game{Opponent: comer, Outcome: rating.Win}

	return []periodCase{
		{
			"NaN player rating",
			system,
			Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06},
			[]Game{win},
			rating.ErrInvalidSkill,
		},
		{
			"NaN opponent rating",
			system,
			comer,
			[]Game{{Opponent: Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}, Outcome: rating.Win}},
			rating.ErrInvalidSkill,
		},
		{
			"infinite player deviation",
			system,
			Skill{Rating: 1500, Deviation: math.Inf(1), Volatility: 0.06},
			[]Game{win},
			rating.ErrInvalidSkill,
		},
		{
			"infinite opponent deviation",
			system,
			comer,
			[]Game{{Opponent: Skill{Rating: 1500, Deviation: math.Inf(1), Volatility: 0.06}, Outcome: rating.Win}},
			rating.ErrInvalidSkill,
		},
		{
			"zero player deviation",
			system,
			Skill{Rating: 1500, Deviation: 0, Volatility: 0.06},
			[]Game{win},
			rating.ErrInvalidSkill,
		},
		{
			"zero player volatility",
			system,
			Skill{Rating: 1500, Deviation: 350, Volatility: 0},
			[]Game{win},
			rating.ErrInvalidSkill,
		},
		{
			"unsupported outcome value 9",
			system,
			comer,
			[]Game{{Opponent: comer, Outcome: rating.Outcome(9)}},
			rating.ErrUnsupported,
		},
		{
			"zero value",
			new(Glicko2),
			comer,
			[]Game{win},
			ErrInvalidOption,
		},
		{
			"a period result beyond the float64 range",
			system,
			Skill{Rating: 1500, Deviation: 350, Volatility: 1e155},
			[]Game{{Opponent: Skill{Rating: 135000, Deviation: 131.25, Volatility: 0.02}, Outcome: rating.Win}},
			ErrNoConvergence,
		},
	}
}

// uninformedCase is one period with a single game that carries no
// information: the player and the game.
type uninformedCase struct {
	name   string
	player Skill
	game   Game
}

// TestRatePeriod_NoInformativeGame checks the idle rule for a period whose
// only game carries no information: whatever the outcome, the result is
// exactly the one the same player gets from one idle period.
func TestRatePeriod_NoInformativeGame(t *testing.T) {
	t.Parallel()

	system := Default()

	for _, tc := range uninformedCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := system.RatePeriod(tc.player, tc.game)
			if err != nil {
				t.Fatalf("RatePeriod(%v, %v): %v", tc.player, tc.game, err)
			}

			want, err := system.Idle(tc.player, 1)
			if err != nil {
				t.Fatalf("Idle(%v, 1): %v", tc.player, err)
			}

			if got != want {
				t.Errorf("RatePeriod() = %v, want the idle skill %v", got, want)
			}
		})
	}
}

// uninformedCases lists the two games that leave the variance sum of step 3
// at 0: an opponent whose deviation 1e200 is finite, so it passes the skill
// check, but overflows phi squared, so its weight g is 0; and an opponent so
// far above the player that the expected score E is 0, so E (1 - E) is 0.
func uninformedCases() []uninformedCase {
	return []uninformedCase{
		{
			"opponent deviation 1e200 weighs nothing",
			examplePlayer,
			Game{Opponent: Skill{Rating: 1500, Deviation: 1e200, Volatility: 0.06}, Outcome: rating.Win},
		},
		{
			"a certain loss carries no information",
			examplePlayer,
			Game{Opponent: Skill{Rating: 1e6, Deviation: 200, Volatility: 0.06}, Outcome: rating.Loss},
		},
	}
}

// TestIdle_Rejects checks the validation of an idle period.
func TestIdle_Rejects(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		periods   int
		player    Skill
		wantError error
	}{
		{"negative periods", -1, Default().Newcomer(), ErrInvalidOption},
		{"NaN rating", 1, Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}, rating.ErrInvalidSkill},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Default().Idle(tc.player, tc.periods)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("Idle() error = %v, want %v", err, tc.wantError)
			}

			if got != (Skill{}) {
				t.Errorf("Idle() skill = %v, want the zero value", got)
			}
		})
	}
}
