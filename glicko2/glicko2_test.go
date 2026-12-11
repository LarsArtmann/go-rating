package glicko2

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// Named tolerances, so each assertion states how precise its expectation is.
const (
	formulaTolerance  = 1e-9  // hardcoded results of an independent python recomputation of the paper's formulas
	duelSwapTolerance = 1e-12 // duel results that must agree apart from floating-point rounding
)

// duelWinner is Default's newcomer after winning one duel against another
// newcomer (independent python recomputation of steps 1 to 8, 17 digits).
var duelWinner = Skill{Rating: 1662.3108939062977, Deviation: 290.31896371798047, Volatility: 0.059999675372338142}

func isUsable(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// assertSkillNear fails when any field of got misses want by more than tolerance.
func assertSkillNear(t *testing.T, got, want Skill, tolerance float64) {
	t.Helper()
	assertNear(t, "rating", got.Rating, want.Rating, tolerance)
	assertNear(t, "deviation", got.Deviation, want.Deviation, tolerance)
	assertNear(t, "volatility", got.Volatility, want.Volatility, tolerance)
}

// TestDefault checks Glickman's newcomer settings.
func TestDefault(t *testing.T) {
	t.Parallel()

	want := Skill{Rating: 1500, Deviation: 350, Volatility: 0.06}
	if got := Default().Newcomer(); got != want {
		t.Errorf("Default().Newcomer() = %v, want %v", got, want)
	}
}

// optionCase is one New check: the options, the expected error (nil = valid), the wanted newcomer.
type optionCase struct {
	name    string
	options []Option
	wantErr error
	want    Skill
}

// TestNew checks that valid options apply and every out-of-range option fails with ErrInvalidOption.
func TestNew(t *testing.T) {
	t.Parallel()

	for _, tc := range newCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := New(tc.options...)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tc.wantErr)
			}

			if err != nil {
				return
			}

			if got.Newcomer() != tc.want {
				t.Errorf("Newcomer() = %v, want %v", got.Newcomer(), tc.want)
			}
		})
	}
}

// newCases lists the applied valid options and every invalid tau and initial value.
func newCases() []optionCase {
	comer := Skill{Rating: 1500, Deviation: 350, Volatility: 0.06}

	return []optionCase{
		{
			"Initial applies its values",
			[]Option{Initial(1400, 50, 0.05)},
			nil,
			Skill{Rating: 1400, Deviation: 50, Volatility: 0.05},
		},
		{"Tau at the 0.3 minimum is accepted", []Option{Tau(0.3)}, nil, comer},
		{"tau 0.29 is rejected", []Option{Tau(0.29)}, ErrInvalidOption, Skill{}},
		{"tau 1.21 is rejected", []Option{Tau(1.21)}, ErrInvalidOption, Skill{}},
		{"NaN tau is rejected", []Option{Tau(math.NaN())}, ErrInvalidOption, Skill{}},
		{"infinite tau is rejected", []Option{Tau(math.Inf(1))}, ErrInvalidOption, Skill{}},
		{"NaN initial rating is rejected", []Option{Initial(math.NaN(), 350, 0.06)}, ErrInvalidOption, Skill{}},
		{"zero initial deviation is rejected", []Option{Initial(1500, 0, 0.06)}, ErrInvalidOption, Skill{}},
		{"negative initial deviation is rejected", []Option{Initial(1500, -350, 0.06)}, ErrInvalidOption, Skill{}},
		{
			"infinite initial deviation is rejected",
			[]Option{Initial(1500, math.Inf(1), 0.06)},
			ErrInvalidOption,
			Skill{},
		},
		{"zero initial volatility is rejected", []Option{Initial(1500, 350, 0)}, ErrInvalidOption, Skill{}},
		{"negative initial volatility is rejected", []Option{Initial(1500, 350, -0.06)}, ErrInvalidOption, Skill{}},
	}
}

// FuzzRatePeriod checks that RatePeriod answers any input with an error or a
// usable skill: finite rating, positive finite deviation and volatility.
func FuzzRatePeriod(f *testing.F) {
	f.Add(1500.0, 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(math.NaN(), 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, 350.0, 0.06, math.Inf(1), 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, 0.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, -350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, 350.0, 0.0, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(1e300, 350.0, 0.06, 1e300, 350.0, 0.06, uint8(rating.Win))
	f.Add(-1e300, 350.0, 0.06, -1e300, 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(9))
	f.Fuzz(func(t *testing.T, pr, pd, pv, or, od, ov float64, outcome uint8) {
		player := Skill{Rating: pr, Deviation: pd, Volatility: pv}
		opponent := Game{Opponent: Skill{Rating: or, Deviation: od, Volatility: ov}, Outcome: rating.Outcome(outcome)}

		got, err := Default().RatePeriod(player, opponent)
		switch {
		case err != nil:
			return // any rejection is a fine outcome
		case !isUsable(got.Rating):
			t.Errorf("rating %v is not finite", got.Rating)
		case !(got.Deviation > 0) || !isUsable(got.Deviation):
			t.Errorf("deviation %v is not positive and finite", got.Deviation)
		case !(got.Volatility > 0) || !isUsable(got.Volatility):
			t.Errorf("volatility %v is not positive and finite", got.Volatility)
		}
	})
}

// Example rates the paper's player (1500/200/0.06) against one 1400/30
// opponent and prints the updated rating, deviation and volatility.
func Example() {
	system := Default()
	player := Skill{Rating: 1500, Deviation: 200, Volatility: 0.06}
	opponent := Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}

	after, err := system.RatePeriod(player, Game{Opponent: opponent, Outcome: rating.Win})
	if err != nil {
		fmt.Printf("error: %v\n", err)

		return
	}

	fmt.Printf("rating %.2f, deviation %.2f, volatility %.2f\n", after.Rating, after.Deviation, after.Volatility)
	// Output: rating 1563.56, deviation 175.40, volatility 0.06
}
