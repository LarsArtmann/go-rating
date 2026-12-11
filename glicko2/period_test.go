// This file tests the rating period of Glicko-2: the rejections of RatePeriod and of Idle.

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
