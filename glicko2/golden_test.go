package glicko2

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// Tolerances for the checks against Glickman's worked example, named so each
// assertion states how precise its expectation is.
const (
	paperPrintTolerance = 0.05   // the paper prints r' and RD' to two decimals
	paperVolTolerance   = 0.0001 // the paper prints sigma' to five decimals
	exactTolerance      = 1e-6   // independent recomputation of steps 1 to 8
	idleTolerance       = 1e-3   // idle-period deviation growth
	scoreSumTolerance   = 1e-12  // two-sided expected scores
)

// The paper's example: a player rated 1500 with deviation 200 and volatility
// 0.06 beats a 1400-rated opponent (deviation 30), loses to a 1550-rated one
// (deviation 100) and to a 1700-rated one (deviation 300), in that order,
// under the system constant tau 0.5. Opponents' volatilities are irrelevant
// per the paper but must be positive to be usable skills.
var (
	examplePlayer = Skill{Rating: 1500, Deviation: 200, Volatility: 0.06}
	exampleGames  = []Game{
		{Opponent: Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}, Outcome: rating.Win},
		{Opponent: Skill{Rating: 1550, Deviation: 100, Volatility: 0.06}, Outcome: rating.Loss},
		{Opponent: Skill{Rating: 1700, Deviation: 300, Volatility: 0.06}, Outcome: rating.Loss},
	}
)

// expectation is one expected result of the paper's worked example with the
// tolerance each of its three numbers needs.
type expectation struct {
	name                      string
	rating, ratingTolerance   float64
	deviation, deviationTol   float64
	volatility, volatilityTol float64
}

// assertNear fails the test when got misses want by more than tolerance.
func assertNear(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()

	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.17g, want %.17g within %g", name, got, want, tolerance)
	}
}

// exampleSystem builds the example's system: the default settings with tau 0.5.
func exampleSystem(t *testing.T) *Glicko2 {
	t.Helper()

	system, err := New(Tau(0.5))
	if err != nil {
		t.Fatalf("New(Tau(0.5)): %v", err)
	}

	return system
}

// examplePeriod rates the example's one rating period, failing on any error.
func examplePeriod(t *testing.T, system *Glicko2) Skill {
	t.Helper()

	got, err := system.RatePeriod(examplePlayer, exampleGames...)
	if err != nil {
		t.Fatalf("RatePeriod: %v", err)
	}

	return got
}

// exampleExpectations holds the paper's printed result and the exact result of
// an independent recomputation of the paper's steps 1 to 8 (17 significant
// digits).
func exampleExpectations() []expectation {
	return []expectation{
		{
			name:   "paper printed result",
			rating: 1464.06, ratingTolerance: paperPrintTolerance,
			deviation: 151.52, deviationTol: paperPrintTolerance,
			volatility: 0.05999, volatilityTol: paperVolTolerance,
		},
		{
			name:   "exact recomputation of steps 1 to 8",
			rating: 1464.0506705393013, ratingTolerance: exactTolerance,
			deviation: 151.51652412385727, deviationTol: exactTolerance,
			volatility: 0.059995984286488495, volatilityTol: exactTolerance,
		},
	}
}

// checkExpectation fails when got misses any field of the expected result.
func checkExpectation(t *testing.T, got Skill, want expectation) {
	t.Helper()
	assertNear(t, "rating", got.Rating, want.rating, want.ratingTolerance)
	assertNear(t, "deviation", got.Deviation, want.deviation, want.deviationTol)
	assertNear(t, "volatility", got.Volatility, want.volatility, want.volatilityTol)
}

// TestRatePeriod_GlickmanExample rates the paper's worked example through the
// exported API and checks the printed final rating, deviation and volatility
// against the paper's rounding and against exact recomputed values.
func TestRatePeriod_GlickmanExample(t *testing.T) {
	t.Parallel()

	got := examplePeriod(t, exampleSystem(t))
	for _, want := range exampleExpectations() {
		t.Run(want.name, func(t *testing.T) {
			t.Parallel()
			checkExpectation(t, got, want)
		})
	}
}

// TestDuel_MatchesRatePeriod checks that rating the example player and its
// first opponent through Duel equals each side's own one-game rating period.
func TestDuel_MatchesRatePeriod(t *testing.T) {
	t.Parallel()

	system := exampleSystem(t)
	player, opponent := examplePlayer, exampleGames[0].Opponent

	aAfter, bAfter, err := system.Duel(player, opponent, rating.Win)
	if err != nil {
		t.Fatalf("Duel: %v", err)
	}

	playerWant, err := system.RatePeriod(player, exampleGames[0])
	if err != nil {
		t.Fatalf("player RatePeriod: %v", err)
	}

	if aAfter != playerWant {
		t.Errorf("player after Duel = %v, want %v", aAfter, playerWant)
	}

	opponentWant, err := system.RatePeriod(opponent, Game{Opponent: player, Outcome: rating.Loss})
	if err != nil {
		t.Fatalf("opponent RatePeriod: %v", err)
	}

	if bAfter != opponentWant {
		t.Errorf("opponent after Duel = %v, want %v", bAfter, opponentWant)
	}
}

// idleCase is one check of the idle rule: the system, the player, the number
// of periods and the deviation expected within tolerance.
type idleCase struct {
	name      string
	system    *Glicko2
	player    Skill
	periods   int
	deviation float64
	tolerance float64
}

// TestIdle checks the idle-period rule: rating and volatility stay unchanged,
// the deviation grows each period in one step, and it is capped at the larger
// of the player's own deviation and the newcomer's, so it is never lowered.
func TestIdle(t *testing.T) {
	t.Parallel()

	for _, tc := range idleCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.system.Idle(tc.player, tc.periods)
			if err != nil {
				t.Fatalf("Idle(%v, %d): %v", tc.player, tc.periods, err)
			}

			if got.Rating != tc.player.Rating || got.Volatility != tc.player.Volatility {
				t.Errorf("rating/volatility = %v/%v, want unchanged %v/%v",
					got.Rating, got.Volatility, tc.player.Rating, tc.player.Volatility)
			}

			assertNear(t, "deviation", got.Deviation, tc.deviation, tc.tolerance)
		})
	}
}

// idleCases lists one period of the paper's player, grown on the Glicko scale,
// the unchanged player, the cap for ten periods and for the most periods an
// int holds, and the row of the review: with a newcomer deviation of 50, a
// player whose deviation 300 is above it keeps it instead of being cut to 50.
func idleCases(t *testing.T) []idleCase {
	t.Helper()

	example := exampleSystem(t)
	narrow, err := New(Initial(1500, 50, 0.06))
	if err != nil {
		t.Fatalf("New(Initial(1500, 50, 0.06)): %v", err)
	}

	grown := math.Sqrt(examplePlayer.Deviation*examplePlayer.Deviation +
		(examplePlayer.Volatility*scaleFactor)*(examplePlayer.Volatility*scaleFactor))
	wide := Skill{Rating: 1500, Deviation: 300, Volatility: 0.06}

	return []idleCase{
		{"one period grows the deviation", example, examplePlayer, 1, grown, idleTolerance},
		{"zero periods returns the player", example, examplePlayer, 0, examplePlayer.Deviation, 0},
		{"ten periods cap a newcomer", example, example.Newcomer(), 10, example.Newcomer().Deviation, 0},
		{"the most periods an int holds return the cap at once", example, example.Newcomer(), math.MaxInt, example.Newcomer().Deviation, 0},
		{"a deviation above the newcomer's is kept", narrow, wide, 1, wide.Deviation, 0},
	}
}

// scoreCase is one ExpectedScore check: which number of the pairwise scores
// to compare and how precisely.
type scoreCase struct {
	name      string
	sides     []Skill
	value     func(scores []float64) float64
	want      float64
	tolerance float64
}

// expectedScoreCases lists the paper's E for the example player against the
// 1550-rated opponent and the equal-deviation sum rule.
func expectedScoreCases(player, opponent Skill) []scoreCase {
	return []scoreCase{
		{
			name:      "player against the 1550 opponent",
			sides:     []Skill{player, opponent},
			value:     func(scores []float64) float64 { return scores[0] },
			want:      0.43184235610766791, // the paper's E for this pair, printed 0.432
			tolerance: exactTolerance,
		},
		{
			name:      "equal deviations sum to one",
			sides:     []Skill{player, {Rating: 1550, Deviation: 200, Volatility: 0.06}},
			value:     func(scores []float64) float64 { return scores[0] + scores[1] },
			want:      1,
			tolerance: scoreSumTolerance,
		},
	}
}

// TestExpectedScore checks the pairwise expected score of the example player
// against the paper's E and that two equal deviations' scores sum to one.
func TestExpectedScore(t *testing.T) {
	t.Parallel()

	system := exampleSystem(t)
	for _, tc := range expectedScoreCases(examplePlayer, exampleGames[1].Opponent) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			scores, err := system.ExpectedScore(tc.sides)
			if err != nil {
				t.Fatalf("ExpectedScore(%v): %v", tc.sides, err)
			}

			assertNear(t, "expected score", tc.value(scores), tc.want, tc.tolerance)
		})
	}
}
