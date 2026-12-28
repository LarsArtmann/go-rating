// This file fuzzes Fit: every seeded and generated dataset must fit, reject
// or stay finite, and never panic.

package davidson_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// FuzzFit feeds arbitrary pairs, tolerances and iteration limits into Fit:
// every input must yield either an error or a result with a positive finite
// tie parameter and finite abilities, and never a panic.
func FuzzFit(f *testing.F) {
	f.Add(1.0, 2.0, 1e-10, uint8(100))
	f.Add(2.0, 1.0, 1e-10, uint8(100))
	f.Add(3.0, 3.0, 1e-10, uint8(100))
	f.Add(4.0, 4.0, 1e-10, uint8(100))
	f.Add(math.NaN(), 1.0, 1e-10, uint8(100))
	f.Add(1.0, math.NaN(), 1e-10, uint8(100))
	f.Add(math.Inf(1), 1.0, 1e-10, uint8(100))
	f.Add(1.0, math.Inf(-1), 1e-10, uint8(100))
	f.Add(1e300, 1.0, 1e-10, uint8(100))

	f.Fuzz(func(t *testing.T, winner, loser, tolerance float64, iterations uint8) {
		data := davidson.NewDataset[float64]()

		if err := data.Add(winner, loser); err != nil {
			return // a rejected pair, such as a NaN key or a self comparison, has no fit
		}

		if err := data.AddTie(loser, winner); err != nil {
			return // a rejected tie, such as a NaN key or a self comparison, has no fit
		}

		result, err := davidson.Fit(
			data,
			davidson.Tolerance(tolerance),
			davidson.MaxIterations(int(iterations)),
		)
		if err != nil {
			return // any rejection, from invalid options to no convergence, is acceptable
		}

		checkResult(t, winner, loser, tolerance, iterations, result)
	})
}

// checkResult asserts a fitted result: the tie parameter stays positive and
// finite, and every ability stays finite.
func checkResult(
	t *testing.T,
	winner, loser, tolerance float64,
	iterations uint8,
	result davidson.Result[float64],
) {
	t.Helper()

	if nonFinite(result.Tie) || result.Tie <= 0 {
		t.Fatalf(
			"Fit(winner %v, loser %v, tolerance %v, iterations %d) gave the tie parameter %v, "+
				"want positive and finite; result: %+v",
			winner, loser, tolerance, iterations, result.Tie, result,
		)
	}

	for competitor, skill := range result.Skills {
		if nonFinite(skill.Ability) {
			t.Fatalf(
				"Fit(winner %v, loser %v, tolerance %v, iterations %d) gave competitor %v "+
					"the ability %v, want finite; result: %+v",
				winner, loser, tolerance, iterations, competitor, skill.Ability, result,
			)
		}
	}
}

// nonFinite reports whether x is a NaN or an infinity of either sign.
func nonFinite(x float64) bool {
	return !mathx.Finite(x)
}
