package glicko2

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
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

func isUsable(v float64) bool { return mathx.Finite(v) }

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

// accessorCase is one Skill with the rating and the deviation its two
// accessors must return.
type accessorCase struct {
	name  string
	skill Skill
}

// TestSkill_Interfaces checks the accessors through the interfaces of the
// rating package: Score is the rating, so a Skill is a rating.Skill, and
// Uncertainty is the deviation, so it is a rating.Uncertain as well.
func TestSkill_Interfaces(t *testing.T) {
	t.Parallel()

	for _, tc := range accessorCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var point rating.Skill = tc.skill
			if got := point.Score(); got != tc.skill.Rating {
				t.Errorf("Score() = %v, want the rating %v", got, tc.skill.Rating)
			}

			var uncertain rating.Uncertain = tc.skill
			if got := uncertain.Uncertainty(); got != tc.skill.Deviation {
				t.Errorf("Uncertainty() = %v, want the deviation %v", got, tc.skill.Deviation)
			}
		})
	}
}

// accessorCases lists a skill from three places the package hands one out.
func accessorCases() []accessorCase {
	return []accessorCase{
		{"Default's newcomer", Default().Newcomer()},
		{"the paper's player", examplePlayer},
		{"the winner of a duel between newcomers", duelWinner},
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

// optionErrorCase is one New call with an option a caller wrote that rejects
// its setting: the options and the error the option returns.
type optionErrorCase struct {
	name      string
	options   []Option
	rejection error
}

// TestNew_OptionError checks the error of an option a caller wrote: New
// returns no system and the option's error unchanged, wherever the option
// sits among the others.
func TestNew_OptionError(t *testing.T) {
	t.Parallel()

	for _, tc := range optionErrorCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := New(tc.options...)

			if got != nil {
				t.Errorf("New() system = %v, want nil next to the error", got)
			}

			if !errors.Is(err, ErrInvalidOption) || err.Error() != tc.rejection.Error() {
				t.Errorf("New() error = %v, want the option's error %v unchanged", err, tc.rejection)
			}
		})
	}
}

// ceiling is the largest tau the caller's option cautious accepts.
const ceiling = 0.8

// cautious is an Option a caller writes on top of the package's: it sets tau
// through Tau, unless tau is above ceiling, which it rejects.
func cautious(tau float64) Option {
	return func(system *Glicko2) error {
		if tau > ceiling {
			return errorcontext.Of(ErrInvalidOption, "tau is %v, this program allows at most %v", tau, ceiling)
		}

		return Tau(tau)(system)
	}
}

// optionErrorCases lists a rejecting option alone and between two valid ones.
func optionErrorCases() []optionErrorCase {
	return []optionErrorCase{
		{
			"a lone rejecting option",
			[]Option{cautious(0.9)},
			errorcontext.Of(ErrInvalidOption, "tau is %v, this program allows at most %v", 0.9, ceiling),
		},
		{
			"a rejecting option between valid ones",
			[]Option{Initial(1400, 50, 0.05), cautious(1.2), Tau(0.7)},
			errorcontext.Of(ErrInvalidOption, "tau is %v, this program allows at most %v", 1.2, ceiling),
		},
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
	f.Add(1500.0, 350.0, 1e-170, 1500.0, 350.0, 0.06, uint8(rating.Win))
	f.Add(1500.0, 350.0, 1e155, 1500.0, 350.0, 0.06, uint8(rating.Win))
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

// FuzzRatePeriods checks that RatePeriods answers any input, NaN skills,
// self-games and duplicate pairs included, with an error or usable skills,
// never a panic.
func FuzzRatePeriods(f *testing.F) {
	f.Add("a", "b", 1500.0, 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win), false)
	f.Add("a", "a", 1500.0, 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win), false)
	f.Add("a", "b", math.NaN(), 350.0, 0.06, 1500.0, 350.0, 0.06, uint8(rating.Win), false)
	f.Add("a", "b", 1500.0, 350.0, 1e155, 135000.0, 131.25, 0.02, uint8(rating.Win), false)

	f.Fuzz(func(t *testing.T, a, b string, pr, pd, pv, or, od, ov float64, outcome uint8, self bool) {
		priors := map[string]Skill{
			"a": {Rating: pr, Deviation: pd, Volatility: pv},
			"b": {Rating: or, Deviation: od, Volatility: ov},
		}

		second := b
		if self {
			second = a
		}

		games := []PeriodGame[string]{
			{Player: a, Opponent: b, Outcome: rating.Outcome(outcome)},
			{Player: second, Opponent: a, Outcome: rating.Outcome(outcome)},
		}

		got, err := RatePeriods(Default(), priors, games)
		if err != nil {
			return // any rejection is a fine outcome
		}

		for key, skill := range got {
			switch {
			case !isUsable(skill.Rating):
				t.Errorf("the rating of %q is %v, want finite", key, skill.Rating)
			case !(skill.Deviation > 0) || !isUsable(skill.Deviation):
				t.Errorf("the deviation of %q is %v, want positive and finite", key, skill.Deviation)
			case !(skill.Volatility > 0) || !isUsable(skill.Volatility):
				t.Errorf("the volatility of %q is %v, want positive and finite", key, skill.Volatility)
			}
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
