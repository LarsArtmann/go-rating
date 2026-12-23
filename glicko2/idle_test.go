// This file tests the idle periods of Glicko-2: the one-step deviation against the loop that applies the paper's rule period by period, and the guarantee that Idle never lowers a deviation.

package glicko2

import (
	"fmt"
	"math"
	"testing"
)

// loopTolerance is how far, relative, the one-step deviation may miss the loop
// that applies the paper's idle rule period by period: the loop rounds at
// every period and the one step once, so the two differ by a few units of the
// last place.
const loopTolerance = 1e-12

// growthCase is one player over a number of idle periods, for the one-step
// deviation and for the loop.
type growthCase struct {
	name    string
	player  Skill
	periods int
}

// TestGrownDeviation_MatchesLoop checks that the one-step deviation is the
// paper's idle rule applied period by period: for 1, 2, 5 and 10 periods it
// agrees with the loop to within loopTolerance, relative.
func TestGrownDeviation_MatchesLoop(t *testing.T) {
	t.Parallel()

	for _, tc := range growthCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			want := loopedDeviation(tc.player, tc.periods)
			assertNear(t, "deviation", grownDeviation(tc.player, tc.periods), want, loopTolerance*want)
		})
	}
}

// loopedDeviation is the reference of the one-step deviation: step 6 without a
// game, phi growing to sqrt(phi^2 + sigma^2) on the Glicko-2 scale, applied
// once per period.
func loopedDeviation(player Skill, periods int) float64 {
	phi := player.Deviation / scaleFactor

	for range periods {
		phi = math.Sqrt(phi*phi + player.Volatility*player.Volatility)
	}

	return scaleFactor * phi
}

// growthCases lists the paper's player, a newcomer and a volatile player, each
// over the numbers of periods of the check.
func growthCases() []growthCase {
	players := []struct {
		name   string
		player Skill
	}{
		{"the paper's player", examplePlayer},
		{"a newcomer", Default().Newcomer()},
		{"a volatile player", Skill{Rating: 1500, Deviation: 200, Volatility: 0.5}},
	}
	periods := []int{1, 2, 5, 10}

	cases := make([]growthCase, 0, len(players)*len(periods))
	for _, count := range periods {
		for _, entry := range players {
			cases = append(cases, growthCase{
				name:    fmt.Sprintf("%s after %d periods", entry.name, count),
				player:  entry.player,
				periods: count,
			})
		}
	}

	return cases
}

// keepCase is one system with the volatility its players carry: the players
// of keptPlayers, rated by Idle for one period, keep their deviation.
type keepCase struct {
	name       string
	system     *Glicko2
	volatility float64
}

// TestIdle_NeverLowersDeviation checks what the doc comment of Idle promises:
// with a newcomer deviation of 350 and one of 50, over deviations from 1 to
// 1000, with a volatility that grows them and with one too small to, the
// deviation after one idle period is never under the player's own.
func TestIdle_NeverLowersDeviation(t *testing.T) {
	t.Parallel()

	for _, tc := range keepCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for _, player := range keptPlayers(tc.volatility) {
				got, err := tc.system.Idle(player, 1)
				if err != nil {
					t.Fatalf("Idle(%v, 1): %v", player, err)
				}

				if got.Deviation < player.Deviation {
					t.Errorf("Idle(%v, 1) deviation = %v, want it not under the player's %v",
						player, got.Deviation, player.Deviation)
				}
			}
		})
	}
}

// keepCases lists both systems of the check with Default's volatility and
// with a volatility whose square underflows, so it cannot grow a deviation.
func keepCases(t *testing.T) []keepCase {
	t.Helper()

	narrow, err := New(Initial(1500, 50, 0.06))
	if err != nil {
		t.Fatalf("New(Initial(1500, 50, 0.06)): %v", err)
	}

	return []keepCase{
		{"a newcomer deviation of 350 grows the deviation", Default(), defaultVolatility},
		{"a newcomer deviation of 350 keeps a deviation without growth", Default(), 1e-200},
		{"a newcomer deviation of 50 grows the deviation", narrow, defaultVolatility},
		{"a newcomer deviation of 50 keeps a deviation without growth", narrow, 1e-200},
	}
}

// keptSteps is how many deviations of a dense range keptPlayers adds to its
// fixed ones.
const keptSteps = 200

// keptPlayers returns the players of the check: the deviations around the two
// newcomer deviations and a dense range from 1 to 75, which includes the ones
// whose round trip through the Glicko-2 scale falls an ulp short.
func keptPlayers(volatility float64) []Skill {
	fixed := []float64{1, 50, 200, 349, 350, 351, 400, 1000}

	deviations := make([]float64, len(fixed), len(fixed)+keptSteps)
	copy(deviations, fixed)

	for step := range keptSteps {
		deviations = append(deviations, 1+0.37*float64(step))
	}

	players := make([]Skill, 0, len(deviations))

	for _, deviation := range deviations {
		players = append(players, Skill{Rating: 1500, Deviation: deviation, Volatility: volatility})
	}

	return players
}
