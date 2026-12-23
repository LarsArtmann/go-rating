// This file fuzzes Fit: every seeded and generated dataset must fit, reject
// or stay finite, and never panic.

package davidson_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
)

// FuzzFit feeds arbitrary competitors, tolerances and iteration limits into
// Fit: every input must yield either an error or a result with a positive
// finite tie parameter and finite abilities, and never a panic.
func FuzzFit(f *testing.F) {
	f.Add(1.0, 2.0, 1e-10, uint8(100))
	f.Add(2.0, 1.0, 1e-10, uint8(100))
	f.Add(3.0, 3.0, 1e-10, uint8(100))
	f.Add(4.0, 4.0, 1e-10, uint8(100))
	f.Add(math.NaN(), 1.0, 1e-10, uint8(100))
	f.Add(1.0, math.NaN(), 1e-10, uint8(100))
	f.Add(math.Inf(1), 1.0, 1e-10, uint8(100))
	f.Add(math.Inf(-1), 1.0, 1e-10, uint8(100))
	f.Add(1e300, 1.0, 1e-10, uint8(100))

	f.Fuzz(func(t *testing.T, w, l, tol float64, iterations uint8) {
		data := davidson.NewDataset[float64]()

		if err := data.Add(w, l); err != nil {
			return // any rejection on recording a game is acceptable
		}

		if err := data.AddTie(l, w); err != nil {
			return // any rejection on recording a tie is acceptable
		}

		result, err := davidson.Fit(data, davidson.Tolerance(tol), davidson.MaxIterations(int(iterations)))
		if err != nil {
			return // any rejection on fitting is acceptable
		}

		checkResult(t, w, l, tol, iterations, result)
	})
}

// checkResult asserts a fitted result: the tie parameter stays positive and
// finite, and every ability stays finite.
func checkResult(t *testing.T, w, l, tol float64, iterations uint8, result davidson.Result[float64]) {
	t.Helper()

	if nonFinite(result.Tie) || result.Tie <= 0 {
		t.Fatalf(
			"Fit(%v, %v, %v, %d) returned the result %+v with tie %v, want a positive finite tie parameter",
			w, l, tol, iterations, result, result.Tie,
		)
	}

	for competitor, skill := range result.Skills {
		if nonFinite(skill.Ability) {
			t.Fatalf(
				"Fit(%v, %v, %v, %d) returned the result %+v with ability %v for %v, want finite abilities",
				w, l, tol, iterations, result, skill.Ability, competitor,
			)
		}
	}
}

// nonFinite reports whether x is a NaN or an infinity of either sign.
func nonFinite(x float64) bool {
	return math.IsNaN(x) || math.IsInf(x, 0)
}
