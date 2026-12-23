// This file tests step 5 of the paper: the first value B of the volatility
// iteration through initialB, from both of its branches; the posterior
// volatility of a sigma near the edges of the float64 range; and the guard of
// step 5.5, posterior.

package glicko2

import (
	"errors"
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
				assertNear(t, "B", got, math.Log(improved-tc.phi*tc.phi-tc.v), stepTolerance)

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
		t.Errorf("B = %v, want a - %v*tau = %v, so k = %v", got, tc.wantK, a-tc.wantK*tc.tau, k)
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

// extremeCase is one call of newVolatility with the inputs of step 5 of the
// paper, shaped like stepCase: a volatility near an edge of the float64
// range, which the skill check accepts, and the player's phi, v and delta.
// want is the posterior volatility the objective of the paper has as its root
// for that sigma, 0 when the case checks only the bounds of the result.
type extremeCase struct {
	name  string
	sigma float64
	phi   float64
	v     float64
	delta float64
	tau   float64
	want  float64
}

// posteriorTolerance is how far, relative, the posterior volatility may miss
// want: a = 2 ln(sigma) and e^(A/2) each round once, and the logarithm of a
// sigma near an edge of the float64 range is near 783, where one unit of the
// last place is a relative change of 6e-14.
const posteriorTolerance = 1e-12

// TestNewVolatility_ExtremeVolatility checks the posterior volatility of a
// sigma near the edges of the float64 range: with no error it is above 0 and
// not above sigma, and for a sigma whose square underflows it is sigma itself,
// the root of an objective whose first term vanishes next to a. The result used
// to be 0 or infinity with no error, because a = ln(sigma^2) was minus or plus
// infinity once sigma^2 underflowed or overflowed.
func TestNewVolatility_ExtremeVolatility(t *testing.T) {
	t.Parallel()

	for _, tc := range extremeVolatilities() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := newVolatility(tc.sigma, tc.phi, tc.v, tc.delta, tc.tau)
			if err != nil {
				t.Fatalf("newVolatility() error = %v, want nil for an accepted volatility", err)
			}

			if !(got > 0) || !isUsable(got) || got > tc.sigma*(1+posteriorTolerance) {
				t.Fatalf("volatility = %v, want it above 0, finite and not above sigma %v", got, tc.sigma)
			}

			if tc.want > 0 {
				assertNear(t, "volatility", got, tc.want, posteriorTolerance*tc.want)
			}
		})
	}
}

// extremeVolatilities lists a volatility whose square underflows to 0 and one
// whose square overflows to infinity, each with the inputs of the search
// branch of step 5.2.
func extremeVolatilities() []extremeCase {
	return []extremeCase{
		{"a volatility of 1e-170, whose square underflows", 1e-170, 2, 1, 1, 0.5, 1e-170},
		{"a volatility of 1e155, whose square overflows", 1e155, 2, 1, 1, 0.5, 0},
	}
}

// posteriorCase is one A handed to posterior, step 5.5 of the paper: the
// volatility expected within aTolerance, or 0 next to an error wrapping
// ErrNoConvergence.
type posteriorCase struct {
	name      string
	paperA    float64
	want      float64
	wantError error
}

// aTolerance is how far e^(A/2) may miss the sigma that 2 ln(sigma) came from:
// the exponential of the logarithm differs from its argument by rounding.
const aTolerance = 1e-15

// TestPosterior checks the guard of step 5.5: the volatility of a usable A is
// returned, and an A whose volatility is not above 0 and finite, one beyond
// the range of the exponential or a NaN, is an error wrapping ErrNoConvergence.
func TestPosterior(t *testing.T) {
	t.Parallel()

	for _, tc := range posteriorCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := posterior(tc.paperA)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("posterior(%v) error = %v, want %v", tc.paperA, err, tc.wantError)
			}

			if err != nil {
				return
			}

			assertNear(t, "volatility", got, tc.want, aTolerance)
		})
	}
}

// posteriorCases lists the A of Default's volatility, two whose volatility
// leaves the range of the float64 values, and a NaN.
func posteriorCases() []posteriorCase {
	return []posteriorCase{
		{"twice the logarithm of Default's volatility", 2 * math.Log(defaultVolatility), defaultVolatility, nil},
		{"an A whose volatility overflows", 1500, 0, ErrNoConvergence},
		{"an A whose volatility underflows", -2000, 0, ErrNoConvergence},
		{"a NaN", math.NaN(), 0, ErrNoConvergence},
	}
}
