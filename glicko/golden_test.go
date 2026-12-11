package glicko

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// Tolerances follow the rounding the 1999 paper prints, plus tighter bounds for
// values an independent python3 implementation of the paper's formulas computed
// with 17 significant digits.
const (
	// paperRatingTolerance matches the example's new rating, which the paper
	// prints rounded to a whole number (1464).
	paperRatingTolerance = 0.5
	// paperDeviationTolerance matches the example's new deviation, which the
	// paper prints rounded to one decimal (151.4).
	paperDeviationTolerance = 0.05
	// formulaTolerance covers the independently recomputed formula results.
	formulaTolerance = 1e-6
	// constantTolerance covers the rating-period constant and idle deviations.
	constantTolerance = 1e-9
	// scoreTolerance covers the expected score of one game.
	scoreTolerance = 1e-12
	// exactTolerance requires bit-exact agreement.
	exactTolerance = 0.0

	// exampleStartDeviation is the example player's deviation at the start of
	// the rating period, after the paper's Step 1b.
	exampleStartDeviation = 200

	// expectedExampleRating and expectedExampleDeviation are the example's
	// post-period rating and deviation, computed by an independent python3
	// script implementing the paper's update formulas only.
	expectedExampleRating    = 1464.1064627569112
	expectedExampleDeviation = 151.39890244796931

	// expectedConstant is the paper's constant c = sqrt((350^2 - 50^2) / 30).
	expectedConstant = 63.245553203367585

	// expectedDeviationAfter15 is sqrt(50^2 + 15*c^2), printed exactly by the
	// independent script as 250.00000000000000.
	expectedDeviationAfter15 = 250.0

	// expectedExpectedScore is the paper's E(s|r, rJ, RDJ) for the example
	// player against the 1550-rated opponent, printed 0.432 in the example
	// table, recomputed exactly.
	expectedExpectedScore = 0.43184235355955686
)

// exampleGames are the games of the paper's example: the player beats the
// 1400 opponent and loses to the 1550 and the 1700 opponent.
var exampleGames = []Game{
	{Opponent: Skill{Rating: 1400, Deviation: 30}, Outcome: rating.Win},
	{Opponent: Skill{Rating: 1550, Deviation: 100}, Outcome: rating.Loss},
	{Opponent: Skill{Rating: 1700, Deviation: 300}, Outcome: rating.Loss},
}

// TestRatePeriod_GlickmanExample rates the worked example of Glickman's 1999
// paper: a 1500-rated player with a starting deviation of 200 beats the 1400
// opponent and loses to the 1550 and 1700 opponents. The example demonstrates
// the paper's Step 2 only, so its deviation of 200 is the one Step 1b has
// produced; the player enters the rating period one deviation growth earlier,
// at sqrt(200^2 - c^2), so that RatePeriod's Step 1b lands on 200.
func TestRatePeriod_GlickmanExample(t *testing.T) {
	t.Parallel()

	system := Default()
	player := Skill{
		Rating:    1500,
		Deviation: math.Sqrt(exampleStartDeviation*exampleStartDeviation - system.c*system.c),
	}

	after := ratePeriod(t, system, player, exampleGames...)
	for _, tc := range []struct {
		name  string
		got   float64
		paper float64 // the value the paper prints
		round float64 // the tolerance implied by the paper's rounding
		exact float64 // the independent recomputation
	}{
		{"rating", after.Rating, 1464, paperRatingTolerance, expectedExampleRating},
		{"deviation", after.Deviation, 151.4, paperDeviationTolerance, expectedExampleDeviation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if !within(tc.got, tc.paper, tc.round) {
				t.Errorf(
					"%v = %v, want the paper's %v within its printed rounding of %v",
					tc.name,
					tc.got,
					tc.paper,
					tc.round,
				)
			}

			if !within(tc.got, tc.exact, formulaTolerance) {
				t.Errorf(
					"%v = %v, want the independent recomputation %v within %v",
					tc.name,
					tc.got,
					tc.exact,
					formulaTolerance,
				)
			}
		})
	}
}

// TestDefault_Constant checks Default's constant c against the paper's
// derivation: 350 = sqrt(50^2 + c^2 * 30), so a typical deviation of 50
// reaches the 350 cap exactly after 30 idle rating periods.
func TestDefault_Constant(t *testing.T) {
	t.Parallel()

	system := Default()
	typical := Skill{Rating: 1500, Deviation: 50}

	after30, err := system.Idle(typical, 30)
	if err != nil {
		t.Fatalf("Idle(30) error = %v", err)
	}

	after15, err := system.Idle(typical, 15)
	if err != nil {
		t.Fatalf("Idle(15) error = %v", err)
	}

	for _, tc := range []struct {
		name string
		got  float64
		want float64
		tol  float64
	}{
		{"constant c is sqrt((350^2-50^2)/30)", system.c, expectedConstant, constantTolerance},
		{"30 idle periods reach the 350 cap exactly", after30.Deviation, 350, exactTolerance},
		{"15 idle periods reach sqrt(50^2+15*c^2)", after15.Deviation, expectedDeviationAfter15, constantTolerance},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if !within(tc.got, tc.want, tc.tol) {
				t.Errorf("%v: got %v, want %v within %v", tc.name, tc.got, tc.want, tc.tol)
			}
		})
	}
}

// TestDuel_MatchesRatePeriod checks that rating the example player against the
// first example opponent as a duel equals rating the same one-game period.
func TestDuel_MatchesRatePeriod(t *testing.T) {
	t.Parallel()

	system := Default()
	player := Skill{Rating: 1500, Deviation: exampleStartDeviation}
	opponent := exampleGames[0].Opponent

	duel, _, err := system.Duel(player, opponent, rating.Win)
	if err != nil {
		t.Fatalf("Duel error = %v", err)
	}

	period := ratePeriod(t, system, player, Game{Opponent: opponent, Outcome: rating.Win})
	if duel != period {
		t.Errorf("Duel winner = %v, want RatePeriod's %v exactly", duel, period)
	}
}

// TestExpectedScore checks the expected score of the example player against
// the 1550-rated opponent: the paper's E(s|r, rJ, RDJ) for that pair, which
// the example table prints as 0.432.
func TestExpectedScore(t *testing.T) {
	t.Parallel()

	system := Default()
	player := Skill{Rating: 1500, Deviation: exampleStartDeviation}
	opponent := Skill{Rating: 1550, Deviation: 100}

	scores, err := system.ExpectedScore([]Skill{player, opponent})
	if err != nil {
		t.Fatalf("ExpectedScore error = %v", err)
	}

	if !within(scores[0], expectedExpectedScore, scoreTolerance) {
		t.Errorf("expected score = %v, want %v within %v", scores[0], expectedExpectedScore, scoreTolerance)
	}
}

// ratePeriod asserts the rating period succeeds and returns the updated skill.
func ratePeriod(t *testing.T, system *Glicko, player Skill, games ...Game) Skill {
	t.Helper()

	after, err := system.RatePeriod(player, games...)
	if err != nil {
		t.Fatalf("RatePeriod error = %v", err)
	}

	return after
}

// within reports whether got and want agree within tolerance.
func within(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}
