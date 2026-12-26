package glicko2

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// ErrNoConvergence is returned by newVolatility when the Illinois iteration
// fails to narrow the bracket to the convergence tolerance within the
// permitted number of iterations, or when it ends at a volatility that is not
// positive and finite, and by RatePeriod when the skill the period ends at is
// not usable because steps 6 to 8 have no finite float64 value.
var ErrNoConvergence error = errorfamily.NewRejection("glicko2.no_convergence", "volatility iteration did not converge")

const (
	// convergenceTolerance is epsilon in step 5 of Glickman's "Example of the
	// Glicko-2 system" (2012): iteration stops once |B - A| <= 0.000001.
	convergenceTolerance = 0.000001

	// maxVolatilityIterations bounds the Illinois iteration. Glickman reports
	// a median of 5, a mean of 5.6 and a maximum of 19 iterations over 10000
	// simulations, so this cap leaves a wide safety margin.
	maxVolatilityIterations = 100
)

// newVolatility returns the new volatility sigma' for a player whose current
// volatility is sigma, whose rating deviation on the Glicko-2 scale is phi,
// and whose rating period produced the estimated variance v and the
// improvement delta. The system constant tau constrains how far the
// volatility may move. It implements step 5 of Glickman's "Example of the
// Glicko-2 system" (2012) and returns an error wrapping ErrNoConvergence if
// the iteration exceeds maxVolatilityIterations without meeting the
// convergence tolerance, or if it ends at a volatility that is not positive
// and finite. A volatility whose square meets the float64 limit, about
// 1.3e154, overflows the objective of the step: the iteration then ends at
// the prior volatility within float precision and reports no error; the
// rating and the deviation of the rating period still update, and RatePeriod
// reports an error when the result of the period leaves the float64 range.
func newVolatility(sigma, phi, v, delta, tau float64) (float64, error) {
	// Step 5.1: a = ln(sigma^2), written as 2 ln(sigma) so that it stays finite
	// for every positive sigma: sigma^2 underflows to 0 below about 1e-162 and
	// overflows to infinity above about 1e154.
	a := 2 * math.Log(sigma)
	f := func(x float64) float64 {
		return volatilityObjective(x, a, phi, v, delta, tau)
	}

	// Step 5.2: initial values A = a and the bracketing partner B.
	paperA := a
	paperB := initialB(a, phi, v, delta, tau, f)

	// Steps 5.3-5.4: regula falsi with the Illinois halving rule.
	paperA, err := narrowBracket(paperA, paperB, f(paperA), f(paperB), f)
	if err != nil {
		return 0, err
	}

	// Step 5.5: sigma' = e^(A/2).
	return posterior(paperA)
}

// posterior returns sigma' = e^(A/2), step 5.5 of the paper, for the A the
// iteration ended at; an A whose volatility is not positive and finite is an
// error wrapping ErrNoConvergence, because no later period could use it.
func posterior(paperA float64) (float64, error) {
	sigmaPrime := math.Exp(paperA / 2)
	if !mathx.Finite(sigmaPrime) || sigmaPrime <= 0 {
		return 0, errorcontext.Of(ErrNoConvergence, "the iterated volatility is %v, it must be positive and finite",
			sigmaPrime)
	}

	return sigmaPrime, nil
}

// initialB returns the initial value B that brackets ln(sigma'^2) together
// with A = a, following step 5.2 of the paper: if delta^2 > phi^2 + v then
// B = ln(delta^2 - phi^2 - v); otherwise B = a - k*tau for the smallest
// integer k >= 1 with f(a - k*tau) >= 0.
func initialB(a, phi, v, delta, tau float64, f func(float64) float64) float64 {
	if delta*delta > phi*phi+v {
		return math.Log(delta*delta - phi*phi - v)
	}
	// Paper step 5.2 (ii): k starts at 1 and grows until the sign condition
	// holds; f tends to +infinity as its argument tends to -infinity, so the
	// search terminates for positive tau.
	k := 1.0
	for f(a-k*tau) < 0 {
		k++
	}

	return a - k*tau
}

// volatilityObjective evaluates the objective f(x) of step 5.1 of the paper:
//
//	f(x) = e^x (delta^2 - phi^2 - v - e^x) / (2 (phi^2 + v + e^x)^2)
//	       - (x - a) / tau^2
func volatilityObjective(x, a, phi, v, delta, tau float64) float64 {
	eX := math.Exp(x)
	denominator := phi*phi + v + eX
	first := eX * (delta*delta - phi*phi - v - eX) / (2 * denominator * denominator)

	return first - (x-a)/(tau*tau)
}

// narrowBracket iterates the Illinois algorithm of paper step 5.4: starting
// from the bracket A, B with function values fA, fB, it narrows the bracket
// until |B - A| <= convergenceTolerance and returns the final A. The
// arguments paperA and paperB hold the paper's A and B, and valueA and
// valueB hold their objective values. It returns an error wrapping
// ErrNoConvergence, reporting the number of iterations performed, if
// maxVolatilityIterations is exhausted first.
func narrowBracket(paperA, paperB, valueA, valueB float64, f func(float64) float64) (float64, error) {
	for iteration := 1; math.Abs(paperB-paperA) > convergenceTolerance; iteration++ {
		if iteration > maxVolatilityIterations {
			return 0, errorcontext.Of(ErrNoConvergence, "after %s the bracket is still wider than %g",
				errorcontext.Count(iteration-1, "iteration"), convergenceTolerance)
		}
		// Step 5.4 (a): false-position interpolation.
		paperC := paperA + (paperA-paperB)*valueA/(valueB-valueA)
		valueC := f(paperC)
		// Step 5.4 (b): Illinois halving rule keeps fA from blocking progress.
		if valueC*valueB <= 0 {
			paperA, valueA = paperB, valueB
		} else {
			valueA /= 2
		}
		// Step 5.4 (c): shift the bracket's active end.
		paperB, valueB = paperC, valueC
	}
	// Step 5.4 (d): |B - A| <= epsilon, so A brackets ln(sigma'^2).
	return paperA, nil
}
