// This file tests step 5.2 of the paper through initialB: the first value B
// of the volatility iteration, from both of its branches.

package glicko2

import (
	"math"
	"testing"
)

// stepTolerance is how far B may miss the formula of the doc comment: the
// test evaluates the same expression on the first branch, and the k of the
// search is a ratio of two rounded differences.
const stepTolerance = 1e-9

// stepCase is one call of initialB with the inputs of step 5 of the paper:
// the volatility sigma, the deviation phi and the period's v and delta on
// the Glicko-2 scale, and the system constant tau. wantK is the step the
// search of step 5.2 (ii) must stop at, zero when delta^2 > phi^2 + v, where
// the search does not run.
type stepCase struct {
	name  string
	sigma float64
	phi   float64
	v     float64
	delta float64
	tau   float64
	wantK float64
}

// TestInitialB pins the contract of the doc comment of initialB on both of
// its branches: with delta^2 > phi^2 + v the result is ln(delta^2 - phi^2 -
// v), otherwise a - k*tau for the smallest integer k of at least 1 with
// f(a - k*tau) >= 0, f being the objective of step 5.1.
func TestInitialB(t *testing.T) {
	t.Parallel()

	for _, tc := range stepCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := math.Log(tc.sigma * tc.sigma) // step 5.1
			objective := func(x float64) float64 {
				return volatilityObjective(x, a, tc.phi, tc.v, tc.delta, tc.tau)
			}

			got := initialB(a, tc.phi, tc.v, tc.delta, tc.tau, objective)

			improved := tc.delta * tc.delta
			if improved > tc.phi*tc.phi+tc.v {
				assertNear(t, "B", got, math.Log(improved - tc.phi*tc.phi - tc.v), stepTolerance)

				return
			}

			checkSearch(t, tc, a, objective, got)
		})
	}
}

// checkSearch fails unless got is a - k*tau with the k of the case, and k is
// the smallest integer of at least 1 at which objective is not negative.
func checkSearch(t *testing.T, tc stepCase, a float64, objective func(float64) float64, got float64) {
	t.Helper()

	if k := (a - got) / tc.tau; math.Abs(k-tc.wantK) > stepTolerance {
		t.Errorf("B = %v, want a - %v*tau = %v, so k = %v", got, tc.wantK, a - tc.wantK*tc.tau, k)
	}

	if value := objective(got); value < 0 {
		t.Errorf("f(B) = %v, want it not negative", value)
	}

	for k := 1.0; k < tc.wantK; k++ {
		if value := objective(a - k*tc.tau); value >= 0 {
			t.Errorf("f(a - %v*tau) = %v, want it negative: %v is not the smallest k", k, value, k)
		}
	}
}

// stepCases lists one input of the first branch and two of the search. The
// search takes a second step only for a tau above 2: whenever delta^2 <=
// phi^2 + v the first term of f lies between -1/2 and 0, and at a - tau its
// second term is 1/tau, so f(a - tau) is negative only then. New caps tau at
// 1.2, so no system reaches the second step; this direct call does.
func stepCases() []stepCase {
	return []stepCase{
		{
			name:  "a large improvement takes the logarithm",
			sigma: 0.06,
			phi:   2,
			v:     1,
			delta: 3,
			tau:   0.5,
			wantK: 0,
		},
		{
			name:  "a tau of the system's range stops after one step",
			sigma: 0.06,
			phi:   2,
			v:     1,
			delta: 1,
			tau:   0.5,
			wantK: 1,
		},
		{
			name:  "a tau above 2 takes a second step",
			sigma: 1,
			phi:   0.08,
			v:     0.0036,
			delta: 0,
			tau:   3,
			wantK: 2,
		},
	}
}
