// This file fuzzes Fit: every seeded and generated dataset must fit, reject
// or stay finite, and never panic.

package plackettluce_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/plackettluce"
)

// FuzzFit feeds arbitrary rankings, tolerances and iteration limits into Fit:
// every input must yield either an error or skills with finite abilities, and
// never a panic.
func FuzzFit(f *testing.F) {
	f.Add(1.0, 2.0, 3.0, 1e-10, uint8(50))
	f.Add(3.0, 2.0, 1.0, 1e-10, uint8(50))
	f.Add(math.NaN(), 1.0, 2.0, 1e-10, uint8(50))
	f.Add(math.Inf(1), 1.0, 2.0, 1e-10, uint8(50))
	f.Add(math.Inf(-1), 1.0, 2.0, 1e-10, uint8(50))
	f.Add(1.0, 1.0, 2.0, 1e-10, uint8(50))
	f.Add(1e300, -1e300, 0.0, 1e-10, uint8(50))
	f.Add(1.0, 2.0, 3.0, 0.5, uint8(1))

	f.Fuzz(func(t *testing.T, first, second, third, tol float64, iterations uint8) {
		data := plackettluce.NewDataset[float64]()

		if err := data.AddRanking([]float64{first, second, third}); err != nil {
			return // a rejected ranking, such as a NaN key or a repeated one, has no fit
		}

		if err := data.AddRanking([]float64{second, third, first}); err != nil {
			return // the rotation is rejected only when the first one was not
		}

		if err := data.AddRanking([]float64{third, first, second}); err != nil {
			return // the second rotation is rejected only when the earlier ones were not
		}

		skills, err := plackettluce.Fit(
			data,
			plackettluce.Tolerance(tol),
			plackettluce.MaxIterations(int(iterations)),
		)
		if err != nil {
			return // any rejection, from invalid options to never first, is acceptable
		}

		checkAbilities(t, first, second, third, tol, iterations, skills)
	})
}

// checkAbilities asserts that a fitted result carries a finite ability for
// every competitor, naming all inputs and the result on violation.
func checkAbilities(
	t *testing.T,
	first, second, third, tol float64,
	iterations uint8,
	skills map[float64]plackettluce.Skill,
) {
	t.Helper()

	for competitor, skill := range skills {
		if !mathx.Finite(skill.Ability) {
			t.Fatalf(
				"Fit([%v %v %v], tolerance %v, iterations %d) competitor %v has ability %v, want finite; skills: %v",
				first, second, third, tol, iterations, competitor, skill.Ability, skills,
			)
		}
	}
}
