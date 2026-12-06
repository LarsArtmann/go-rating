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
	for _, tc := range newCases() {
		t.Run(tc.name, func(t *testing.T) {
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
	for _, tc := range rejectCases() {
		t.Run(tc.name, func(t *testing.T) {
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

// TestDuel_Loss checks the winner, the loser, swap symmetry and a draw.
func TestDuel_Loss(t *testing.T) {
	system := Default()
	a, b := system.Newcomer(), system.Newcomer()

	won, lost, err := system.Duel(a, b, rating.Win)
	if err != nil {
		t.Fatalf("Duel(win): %v", err)
	}

	t.Run("winner matches the recomputation", func(t *testing.T) {
		assertSkillNear(t, won, duelWinner, formulaTolerance)
	})
	t.Run("loser drops by the winner's gain", func(t *testing.T) {
		assertNear(t, "rating", lost.Rating, 3000-won.Rating, duelSwapTolerance)
	})
	t.Run("swapping the duel swaps the results", func(t *testing.T) {
		duelSwapCheck(t, system, a, b)
	})
	t.Run("draw leaves both newcomers at 1500", func(t *testing.T) {
		x, y, err := system.Duel(a, b, rating.Draw)
		if err != nil {
			t.Fatalf("Duel(draw): %v", err)
		}

		if x.Rating != 1500 || y.Rating != 1500 {
			t.Errorf("draw ratings = %v, %v, want 1500, 1500", x.Rating, y.Rating)
		}
	})
}

// duelSwapCheck fails unless Duel(a,b,Loss) equals the swapped Duel(b,a,Win).
func duelSwapCheck(t *testing.T, system *Glicko2, a, b Skill) {
	t.Helper()

	aLoss, bWin, err := system.Duel(a, b, rating.Loss)
	if err != nil {
		t.Fatalf("Duel(loss): %v", err)
	}

	bWinSwap, aLossSwap, err := system.Duel(b, a, rating.Win)
	if err != nil {
		t.Fatalf("Duel(win): %v", err)
	}

	assertSkillNear(t, aLoss, aLossSwap, duelSwapTolerance)
	assertSkillNear(t, bWin, bWinSwap, duelSwapTolerance)
}

// TestIdle_Rejects checks the validation of an idle period.
func TestIdle_Rejects(t *testing.T) {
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

// TestRate checks a ranked three-way match and the one-side rejection.
func TestRate(t *testing.T) {
	system := Default()

	t.Run("ranks 0,1,1 rate the winner above the tied pair", func(t *testing.T) {
		rateRankOrder(t, system)
	})
	t.Run("one side is rejected", func(t *testing.T) {
		_, err := system.Rate([]Skill{system.Newcomer()}, rating.Match{})
		if !errors.Is(err, rating.ErrTooFewSides) {
			t.Fatalf("Rate() error = %v, want %v", err, rating.ErrTooFewSides)
		}
	})
}

// rateRankOrder rates three newcomers with ranks 0,1,1 — winner against both
// others, then the tied pair — and checks the winner above 1500, pair below.
func rateRankOrder(t *testing.T, system *Glicko2) {
	t.Helper()

	comer := system.Newcomer()

	got, err := system.Rate([]Skill{comer, comer, comer}, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate(): %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("Rate() returned %d skills, want 3", len(got))
	}

	for side, skill := range got {
		if !isUsable(skill.Rating) {
			t.Errorf("side %d rating = %v, want finite", side, skill.Rating)
		}

		if side == 0 && skill.Rating <= 1500 {
			t.Errorf("side 0 rating = %v, want above 1500", skill.Rating)
		}

		if side > 0 && skill.Rating >= 1500 {
			t.Errorf("side %d rating = %v, want below 1500", side, skill.Rating)
		}
	}
}

// TestExpectedScore_ThreeSides checks three equal newcomers and the rejections.
func TestExpectedScore_ThreeSides(t *testing.T) {
	system := Default()
	comer := system.Newcomer()

	t.Run("three equal newcomers expect 0.5 each", func(t *testing.T) {
		got, err := system.ExpectedScore([]Skill{comer, comer, comer})
		if err != nil {
			t.Fatalf("ExpectedScore(): %v", err)
		}

		if len(got) != 3 || got[0] != got[1] || got[1] != got[2] {
			t.Fatalf("ExpectedScore() = %v, want three equal values", got)
		}

		assertNear(t, "score", got[0], 0.5, formulaTolerance) // python recomputation: (0.5+0.5)/2
	})
	t.Run("one side is rejected", func(t *testing.T) {
		_, err := system.ExpectedScore([]Skill{comer})
		if !errors.Is(err, rating.ErrTooFewSides) {
			t.Fatalf("ExpectedScore() error = %v, want %v", err, rating.ErrTooFewSides)
		}
	})
	t.Run("NaN rating is rejected", func(t *testing.T) {
		_, err := system.ExpectedScore([]Skill{comer, {Rating: math.NaN(), Deviation: 350, Volatility: 0.06}})
		if !errors.Is(err, rating.ErrNonFiniteSkill) {
			t.Fatalf("ExpectedScore() error = %v, want %v", err, rating.ErrNonFiniteSkill)
		}
	})
}

// FuzzRatePeriod checks that RatePeriod answers any input with an error or a
// usable skill — finite rating, positive finite deviation and volatility.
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
		got, err := Default().RatePeriod(Skill{Rating: pr, Deviation: pd, Volatility: pv},
			[]Skill{{Rating: or, Deviation: od, Volatility: ov}}, []rating.Outcome{rating.Outcome(outcome)})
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

	after, err := system.RatePeriod(player, []Skill{opponent}, []rating.Outcome{rating.Win})
	if err != nil {
		fmt.Printf("error: %v\n", err)

		return
	}

	fmt.Printf("rating %.2f, deviation %.2f, volatility %.2f\n", after.Rating, after.Deviation, after.Volatility)
	// Output: rating 1563.56, deviation 175.40, volatility 0.06
}
