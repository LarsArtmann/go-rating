package glicko

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// Tolerances and expectations for behaviour golden_test.go does not cover.
// The concrete values are computed by an independent python3 script that
// implements the paper's formulas only, printed with 17 significant digits.
const (
	// swapTolerance covers duel results that must mirror each other and
	// deviations that must be identical on both sides of a draw.
	swapTolerance = 1e-12
	// drawTolerance covers the shared post-draw deviation of two newcomers.
	drawTolerance = 1e-6
	// expectedDrawDeviation is that shared deviation, the same on both sides
	// because the newcomers are identical.
	expectedDrawDeviation = 290.23050609109117
)

func TestDefault(t *testing.T) {
	if newcomer := Default().Newcomer(); newcomer != (Skill{Rating: 1500, Deviation: 350}) {
		t.Errorf("Default().Newcomer() = %v, want {1500 350}", newcomer)
	}
}

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name      string
		options   []Option
		wantErr   error
		wantSkill Skill
	}{
		{"initial applied", []Option{Initial(1400, 50)}, nil, Skill{Rating: 1400, Deviation: 50}},
		{"period constant accepted", []Option{C(20)}, nil, Skill{Rating: 1500, Deviation: 350}},
		{"zero c", []Option{C(0)}, ErrInvalidOption, Skill{}},
		{"negative c", []Option{C(-63.2)}, ErrInvalidOption, Skill{}},
		{"NaN c", []Option{C(math.NaN())}, ErrInvalidOption, Skill{}},
		{"infinite initial rating", []Option{Initial(math.Inf(1), 50)}, ErrInvalidOption, Skill{}},
		{"NaN initial rating", []Option{Initial(math.NaN(), 50)}, ErrInvalidOption, Skill{}},
		{"zero initial deviation", []Option{Initial(1500, 0)}, ErrInvalidOption, Skill{}},
		{"negative initial deviation", []Option{Initial(1500, -350)}, ErrInvalidOption, Skill{}},
		{"NaN initial deviation", []Option{Initial(1500, math.NaN())}, ErrInvalidOption, Skill{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			system, err := New(tc.options...)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("New error = %v, want %v", err, tc.wantErr)
			}

			if err == nil && system.Newcomer() != tc.wantSkill {
				t.Errorf("Newcomer = %v, want %v", system.Newcomer(), tc.wantSkill)
			}
		})
	}
}

func TestRatePeriod_Rejects(t *testing.T) {
	system := Default()
	valid := Skill{Rating: 1500, Deviation: 200}
	newcomer := Skill{Rating: 1500, Deviation: 350}

	win := []rating.Outcome{rating.Win}
	for _, tc := range []struct {
		name      string
		player    Skill
		opponents []Skill
		outcomes  []rating.Outcome
		wantErr   error
	}{
		{"outcome count differs", valid, []Skill{newcomer}, []rating.Outcome{rating.Win, rating.Loss}, ErrMismatchedResult},
		{"NaN player rating", Skill{Rating: math.NaN(), Deviation: 200}, []Skill{newcomer}, win, rating.ErrNonFiniteSkill},
		{"NaN opponent rating", valid, []Skill{{Rating: math.NaN(), Deviation: 350}}, win, rating.ErrNonFiniteSkill},
		{"infinite player deviation", Skill{Rating: 1500, Deviation: math.Inf(1)}, []Skill{newcomer}, win, rating.ErrNonFiniteSkill},
		{"zero player deviation", Skill{Rating: 1500, Deviation: 0}, []Skill{newcomer}, win, ErrInvalidOption},
		{"unknown outcome value", valid, []Skill{newcomer}, []rating.Outcome{9}, rating.ErrUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rejectPeriod(t, system, tc.player, tc.opponents, tc.outcomes, tc.wantErr)
		})
	}
}

// rejectPeriod asserts RatePeriod refuses the given inputs with wantErr and
// leaves the player's skill at the zero value.
func rejectPeriod(
	t *testing.T,
	system *Glicko,
	player Skill,
	opponents []Skill,
	outcomes []rating.Outcome,
	wantErr error,
) {
	t.Helper()

	skill, err := system.RatePeriod(player, opponents, outcomes)
	if !errors.Is(err, wantErr) {
		t.Errorf("RatePeriod error = %v, want %v", err, wantErr)
	}

	if skill != (Skill{}) {
		t.Errorf("skill = %v, want the zero value", skill)
	}
}

func TestRatePeriod_NoGames(t *testing.T) {
	system := Default()
	player := Skill{Rating: 1500, Deviation: 200}

	gameless, err := system.RatePeriod(player, nil, nil)
	if err != nil {
		t.Fatalf("gameless RatePeriod error = %v", err)
	}

	idle, err := system.Idle(player, 1)
	if err != nil {
		t.Fatalf("Idle error = %v", err)
	}

	if gameless != idle {
		t.Errorf("gameless period = %v, want Idle's %v exactly", gameless, idle)
	}
}

func TestRatePeriod_DeviationFloor(t *testing.T) {
	// A period constant near zero keeps the deviation of 1 alive until the
	// game shrinks it; Default's c would grow it to 63 in step 1b and hide
	// the floor. The game alone would leave 29.95, so the period must end at
	// the code's enforced minimum of 30, the paper's recommended floor.
	system, err := New(C(1e-6))
	if err != nil {
		t.Fatalf("New error = %v", err)
	}

	newcomer := Skill{Rating: 1500, Deviation: 350}

	after := ratePeriod(t, system, Skill{Rating: 1500, Deviation: 1}, []Skill{newcomer}, []rating.Outcome{rating.Win})
	if after.Deviation != minDeviation {
		t.Errorf(
			"deviation = %v, want the enforced floor minDeviation = %v (the paper's recommended 30) exactly",
			after.Deviation,
			minDeviation,
		)
	}
}

// sameSkill reports whether two skills agree within tolerance on both fields.
func sameSkill(x, y Skill, tolerance float64) bool {
	return within(x.Rating, y.Rating, tolerance) && within(x.Deviation, y.Deviation, tolerance)
}

func TestDuel_Loss(t *testing.T) {
	system := Default()
	a := Skill{Rating: 1600, Deviation: 50}
	b := Skill{Rating: 1400, Deviation: 300}

	aLoss, bWin, err := system.Duel(a, b, rating.Loss) // (a's result, b's result)
	if err != nil {
		t.Fatalf("Duel error = %v", err)
	}

	bWinSwap, aLossSwap, err := system.Duel(b, a, rating.Win) // (b's result, a's result)
	if err != nil {
		t.Fatalf("Duel error = %v", err)
	}

	if !sameSkill(aLoss, aLossSwap, swapTolerance) || !sameSkill(bWin, bWinSwap, swapTolerance) {
		t.Errorf(
			"Duel(a,b,Loss) = (%v, %v), want the swapped Duel(b,a,Win) = (%v, %v) within %v",
			aLoss,
			bWin,
			aLossSwap,
			bWinSwap,
			swapTolerance,
		)
	}

	newcomer := Skill{Rating: 1500, Deviation: 350}

	aDraw, bDraw, err := system.Duel(newcomer, newcomer, rating.Draw)
	if err != nil {
		t.Fatalf("Duel error = %v", err)
	}

	if aDraw.Rating != 1500 || bDraw.Rating != 1500 {
		t.Errorf("draw ratings = %v, %v, want 1500 for both", aDraw.Rating, bDraw.Rating)
	}

	if !within(aDraw.Deviation, bDraw.Deviation, swapTolerance) ||
		!within(aDraw.Deviation, expectedDrawDeviation, drawTolerance) ||
		aDraw.Deviation >= maxDeviation {
		t.Errorf(
			"draw deviations = %v, %v, want the same shrunk value %v within %v, below %v",
			aDraw.Deviation,
			bDraw.Deviation,
			expectedDrawDeviation,
			drawTolerance,
			maxDeviation,
		)
	}
}

func TestIdle_Rejects(t *testing.T) {
	system := Default()

	for _, tc := range []struct {
		name    string
		player  Skill
		periods int
		wantErr error
	}{
		{"negative periods", Skill{Rating: 1500, Deviation: 50}, -1, ErrInvalidOption},
		{"NaN rating", Skill{Rating: math.NaN(), Deviation: 50}, 1, rating.ErrNonFiniteSkill},
	} {
		t.Run(tc.name, func(t *testing.T) {
			skill, err := system.Idle(tc.player, tc.periods)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Idle error = %v, want %v", err, tc.wantErr)
			}

			if skill != (Skill{}) {
				t.Errorf("skill = %v, want the zero value", skill)
			}
		})
	}
}

func TestRate(t *testing.T) {
	system := Default()
	newcomers := []Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	rated, err := system.Rate(newcomers, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate error = %v", err)
	}

	if len(rated) != len(newcomers) {
		t.Fatalf("len(rated) = %d, want %d", len(rated), len(newcomers))
	}

	for side, skill := range rated {
		if math.IsNaN(skill.Rating) || math.IsInf(skill.Rating, 0) {
			t.Errorf("side %d rating = %v, want a finite number", side, skill.Rating)
		}
	}

	if rated[0].Rating <= 1500 {
		t.Errorf("side 0 rating = %v, want above 1500 after winning both games", rated[0].Rating)
	}

	for _, loser := range rated[1:] {
		if loser.Rating >= 1500 {
			t.Errorf("loser rating = %v, want below 1500", loser.Rating)
		}
	}

	if _, err := system.Rate(newcomers[:1], rating.Match{Ranks: []int{0}}); !errors.Is(err, rating.ErrTooFewSides) {
		t.Errorf("one-side error = %v, want %v", err, rating.ErrTooFewSides)
	}
}

func TestExpectedScore_Sides(t *testing.T) {
	system := Default()
	tri := []Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	scores, err := system.ExpectedScore(tri)
	if err != nil {
		t.Fatalf("ExpectedScore error = %v", err)
	}

	for side, score := range scores {
		if !within(score, 0.5, scoreTolerance) {
			t.Errorf("side %d score = %v, want 0.5 between equal newcomers within %v", side, score, scoreTolerance)
		}

		if !within(score, scores[0], scoreTolerance) {
			t.Errorf("side %d score = %v, want side 0's %v within %v", side, score, scores[0], scoreTolerance)
		}
	}

	if _, err := system.ExpectedScore(tri[:1]); !errors.Is(err, rating.ErrTooFewSides) {
		t.Errorf("one-side error = %v, want %v", err, rating.ErrTooFewSides)
	}

	nan := []Skill{{Rating: math.NaN(), Deviation: 350}, system.Newcomer()}
	if _, err := system.ExpectedScore(nan); !errors.Is(err, rating.ErrNonFiniteSkill) {
		t.Errorf("NaN error = %v, want %v", err, rating.ErrNonFiniteSkill)
	}
}

// FuzzRatePeriod feeds arbitrary player and opponent values and outcomes into
// RatePeriod: every input must yield either an error or a skill with a finite
// rating and a positive finite deviation, and never a panic.
func FuzzRatePeriod(f *testing.F) {
	system := Default()

	f.Add(1500.0, 350.0, 1500.0, 350.0, uint8(rating.Win))
	f.Add(math.NaN(), 350.0, 1500.0, 350.0, uint8(rating.Win))
	f.Add(1500.0, 350.0, math.NaN(), 350.0, uint8(rating.Loss))
	f.Add(math.Inf(1), 50.0, 1500.0, 350.0, uint8(rating.Draw))
	f.Add(math.Inf(-1), 350.0, 1500.0, 350.0, uint8(rating.Win))
	f.Add(1500.0, 0.0, 1500.0, 350.0, uint8(rating.Win))
	f.Add(1500.0, -5.0, 1500.0, 350.0, uint8(rating.Draw))
	f.Add(1e300, 50.0, -1e300, 350.0, uint8(rating.Win))
	f.Add(-1e300, 350.0, 1e300, 50.0, uint8(rating.Loss))
	f.Fuzz(func(t *testing.T, playerRating, playerDev, opponentRating, opponentDev float64, outcome uint8) {
		player := Skill{Rating: playerRating, Deviation: playerDev}
		opponents := []Skill{{Rating: opponentRating, Deviation: opponentDev}}

		skill, err := system.RatePeriod(player, opponents, []rating.Outcome{rating.Outcome(outcome)})
		if err != nil {
			return // any rejection is acceptable
		}

		if math.IsNaN(skill.Rating) || math.IsInf(skill.Rating, 0) ||
			math.IsNaN(skill.Deviation) || math.IsInf(skill.Deviation, 0) || skill.Deviation <= 0 {
			t.Fatalf(
				"RatePeriod(%v, %v) = %v, want finite rating and positive finite deviation",
				player,
				opponents,
				skill,
			)
		}
	})
}

// Example rates the player of Glickman's 1999 example through one rating
// period: the player enters at sqrt(200^2 - c^2) with Default's c, so step 1b
// grows the deviation to the example's 200 before the games are applied, then
// beats the 1400 opponent and loses to the 1550 and 1700 opponents.
func Example() {
	system := Default()
	player := Skill{Rating: 1500, Deviation: math.Sqrt(200*200 - system.c*system.c)}

	skill, err := system.RatePeriod(player, exampleOpponents, exampleOutcomes)
	if err != nil {
		panic(err)
	}

	fmt.Printf("rating: %.2f\ndeviation: %.2f\n", skill.Rating, skill.Deviation)
	// Output:
	// rating: 1464.11
	// deviation: 151.40
}
