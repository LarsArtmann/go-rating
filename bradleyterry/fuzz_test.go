// This file fuzzes Fit: every seeded and generated dataset must fit, reject
// or stay finite, and never panic.

package bradleyterry_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/bradleyterry"
)

// FuzzFit feeds arbitrary pairs, tolerances and iteration limits into Fit:
// every input must yield either an error or skills with finite abilities, and
// never a panic.
func FuzzFit(f *testing.F) {
	f.Add(1.0, 2.0, 1e-10, uint8(50))
	f.Add(2.0, 1.0, 1e-10, uint8(50))
	f.Add(3.0, 3.0, 1e-10, uint8(50))
	f.Add(math.NaN(), 1.0, 1e-10, uint8(50))
	f.Add(1.0, math.NaN(), 1e-10, uint8(50))
	f.Add(math.Inf(1), 1.0, 1e-10, uint8(50))
	f.Add(1.0, math.Inf(-1), 1e-10, uint8(50))
	f.Add(1e300, 1.0, 1e-10, uint8(50))
	f.Add(1e300, -1e300, 1e-10, uint8(50))
	f.Add(0.5, -0.5, 1e-10, uint8(50))

	f.Fuzz(func(t *testing.T, winner, loser, tolerance float64, iterations uint8) {
		data := bradleyterry.NewDataset[float64]()

		if err := data.Add(winner, loser); err != nil {
			return // a rejected pair, such as a NaN key or a self comparison, has no fit
		}

		if err := data.Add(loser, winner); err != nil {
			return // the reverse pair is rejected only when the first one was not
		}

		skills, err := bradleyterry.Fit(
			data,
			bradleyterry.Tolerance(tolerance),
			bradleyterry.MaxIterations(int(iterations)),
		)
		if err != nil {
			return // any rejection, from invalid options to no convergence, is acceptable
		}

		checkAbilities(t, winner, loser, tolerance, iterations, skills)
	})
}

// checkAbilities asserts that a fitted result carries a finite ability for
// every competitor.
func checkAbilities(
	t *testing.T,
	winner, loser, tolerance float64,
	iterations uint8,
	skills map[float64]bradleyterry.Skill,
) {
	t.Helper()

	for competitor, skill := range skills {
		if math.IsNaN(skill.Ability) || math.IsInf(skill.Ability, 0) {
			t.Fatalf(
				"Fit(winner %v, loser %v, tolerance %v, iterations %d) gave competitor %v the ability %v, want finite abilities; skills: %v",
				winner, loser, tolerance, iterations, competitor, skill.Ability, skills,
			)
		}
	}
}
