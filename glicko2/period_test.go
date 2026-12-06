// This file tests the rating period of Glicko-2: the rejections of RatePeriod and of Idle.

package glicko2

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// periodCase is one RatePeriod rejection: the skills, outcomes and expected sentinel error.
type periodCase struct {
	name      string
	player    Skill
	opponents []Skill
	outcomes  []rating.Outcome
	wantErr   error
}

// TestRatePeriod_Rejects checks every RatePeriod validation rule and its zero-value skill.
func TestRatePeriod_Rejects(t *testing.T) {
	t.Parallel()

	for _, tc := range rejectCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Default().RatePeriod(tc.player, tc.opponents, tc.outcomes)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RatePeriod() error = %v, want %v", err, tc.wantErr)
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

	return []periodCase{
		{
			"opponents and outcomes differ in length",
			comer,
			[]Skill{comer},
			[]rating.Outcome{rating.Win, rating.Loss},
			ErrMismatchedResult,
		},
		{
			"NaN player rating",
			Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06},
			[]Skill{comer},
			[]rating.Outcome{rating.Win},
			rating.ErrNonFiniteSkill,
		},
		{
			"NaN opponent rating",
			comer,
			[]Skill{{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}},
			[]rating.Outcome{rating.Win},
			rating.ErrNonFiniteSkill,
		},
		{
			"infinite player deviation",
			Skill{Rating: 1500, Deviation: math.Inf(1), Volatility: 0.06},
			[]Skill{comer},
			[]rating.Outcome{rating.Win},
			rating.ErrNonFiniteSkill,
		},
		{
			"infinite opponent deviation",
			comer,
			[]Skill{{Rating: 1500, Deviation: math.Inf(1), Volatility: 0.06}},
			[]rating.Outcome{rating.Win},
			rating.ErrNonFiniteSkill,
		},
		{
			"zero player deviation",
			Skill{Rating: 1500, Deviation: 0, Volatility: 0.06},
			[]Skill{comer},
			[]rating.Outcome{rating.Win},
			ErrInvalidOption,
		},
		{
			"zero player volatility",
			Skill{Rating: 1500, Deviation: 350, Volatility: 0},
			[]Skill{comer},
			[]rating.Outcome{rating.Win},
			ErrInvalidOption,
		},
		{
			"unsupported outcome value 9",
			comer,
			[]Skill{comer},
			[]rating.Outcome{rating.Outcome(9)},
			rating.ErrUnsupported,
		},
	}
}

// TestIdle_Rejects checks the validation of an idle period.
func TestIdle_Rejects(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		periods int
		player  Skill
		wantErr error
	}{
		{"negative periods", -1, Default().Newcomer(), ErrInvalidOption},
		{"NaN rating", 1, Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}, rating.ErrNonFiniteSkill},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Default().Idle(tc.player, tc.periods)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Idle() error = %v, want %v", err, tc.wantErr)
			}

			if got != (Skill{}) {
				t.Errorf("Idle() skill = %v, want the zero value", got)
			}
		})
	}
}
