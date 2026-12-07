// This file checks that a Davidson fit is a maximum: the likelihood never falls, and an independent optimizer reaches the same abilities and tie parameter.

package davidson

import (
	"errors"
	"fmt"
	"math"
	"testing"

	fitting "github.com/larsartmann/go-rating/internal/fit"
)

// gradient returns the derivatives of the log-likelihood by every ability and by the logarithm of the tie parameter; point holds the abilities followed by that logarithm. Each component is exactly the left minus the right of one maximum-likelihood equation.
func gradient(data *Dataset[string], at map[string]int, point []float64) []float64 {
	names := make([]string, len(at))
	for name, i := range at {
		names[i] = name
	}

	grad := make([]float64, len(point))
	for i, a := range names {
		for j := i + 1; j < len(names); j++ {
			wij, wji, tij := pairCounts(data, a, names[j])
			vi, vj, tieTerm := math.Exp(point[i]), math.Exp(point[j]), math.Exp(point[len(names)]+(point[i]+point[j])/2)
			d, games := vi+vj+tieTerm, wij+wji+tij
			grad[i] += wij + tij/2 - games*(vi+tieTerm/2)/d
			grad[j] += wji + tij/2 - games*(vj+tieTerm/2)/d
			grad[len(names)] += tij - games*tieTerm/d
		}
	}

	return grad
}

// ascend maximises the log-likelihood from all-equal worths and a tie parameter of one by plain gradient ascent on the logarithms of the worths and of the tie parameter, run until the gradient norm is below 1e-10. Abilities are identified up to a constant, which the caller removes.
func ascend(data *Dataset[string]) []float64 {
	at := positions(data)

	point := make([]float64, len(at)+1)
	for range 100000 {
		grad := gradient(data, at, point)
		norm := 0.0

		for i, value := range grad {
			point[i] += stepFraction * value
			norm += value * value
		}

		if math.Sqrt(norm) < 1e-10 {
			return point
		}
	}

	return point
}

func positions(data *Dataset[string]) map[string]int {
	at := make(map[string]int)
	for i, name := range data.Competitors() {
		at[name] = i
	}

	return at
}

// checkOptimizer runs the independent optimizer and compares it with the fit after removing the constant the abilities are identified up to.
func checkOptimizer(t *testing.T, result Result[string]) {
	t.Helper()

	solution := ascend(fourWay)

	shift := 0.0
	for _, ability := range solution[:len(solution)-1] {
		shift += ability / float64(len(solution)-1)
	}

	for i, name := range fourWay.Competitors() {
		assertClose(t, "optimizer ability of "+name, solution[i]-shift, result.Skills[name].Ability, 1e-6)
	}

	assertClose(t, "optimizer tie parameter", math.Exp(solution[len(solution)-1]), result.Tie, 1e-6)
}

// checkPartialFits runs the iteration Fit uses for 1 to 20 updates. With the default tolerance Fit reports ErrNoConvergence for every one of these limits on this dataset, so the partial values are read from the iteration itself.
func checkPartialFits(t *testing.T, full float64) {
	t.Helper()

	previous := math.Inf(-1)

	for updates := 1; updates <= 20; updates++ {
		games, _ := prepared(fourWay) // fourWay is valid; the fit above already checked it
		settings := fitting.Default()
		settings.MaxIterations = updates

		roots, tie, _ := games.iterate(settings)

		likelihood := games.logLikelihood(roots, tie)
		if likelihood < previous-1e-12 {
			t.Errorf("log-likelihood fell from %v to %v after %d updates", previous, likelihood, updates)
		}

		if likelihood > full+1e-9 {
			t.Errorf("%d updates give %v, above the full fit's %v", updates, likelihood, full)
		}

		previous = likelihood
	}

	for _, k := range []int{1, 2, 3, 5, 10, 20} {
		if _, err := Fit(fourWay, MaxIterations(k)); !errors.Is(err, ErrNoConvergence) {
			t.Errorf("MaxIterations(%d): got %v, want ErrNoConvergence", k, err)
		}
	}
}

func TestFit_Maximum(t *testing.T) {
	t.Parallel()

	result := fit(t, fourWay)
	t.Run("likelihood equations hold", func(t *testing.T) {
		t.Parallel()

		point := []float64{
			result.Skills["a"].Ability,
			result.Skills["b"].Ability,
			result.Skills["c"].Ability,
			result.Skills["d"].Ability,
			math.Log(result.Tie),
		}
		for i, residual := range gradient(fourWay, positions(fourWay), point) {
			assertClose(t, fmt.Sprintf("likelihood equation %d", i), residual, 0, 1e-8)
		}
	})
	t.Run(
		"partial fits never lower the likelihood",
		func(t *testing.T) {
			t.Parallel()

			checkPartialFits(t, logLik(t, result, fourWay))
		},
	)
	t.Run("agrees with an independent optimizer", func(t *testing.T) {
		t.Parallel()

		checkOptimizer(t, result)
	})
	t.Run("beats the equal model", func(t *testing.T) {
		t.Parallel()

		equal := Result[string]{Skills: map[string]Skill{"a": {}, "b": {}, "c": {}, "d": {}}, Tie: 1}
		if full, baseline := logLik(t, result, fourWay), logLik(t, equal, fourWay); full <= baseline {
			t.Errorf("log-likelihood %v does not beat the equal model's %v", full, baseline)
		}
	})
}

func handLikelihood(data *Dataset[string], r Result[string]) float64 {
	names, total := data.Competitors(), 0.0
	for i, a := range names {
		for _, b := range names[i+1:] {
			wij, wji, tij := pairCounts(data, a, b)
			vi, vj := math.Exp(r.Skills[a].Ability), math.Exp(r.Skills[b].Ability)
			d := vi + vj + r.Tie*math.Sqrt(vi*vj)
			total += wij*math.Log(vi/d) + wji*math.Log(vj/d) + tij*math.Log(r.Tie*math.Sqrt(vi*vj)/d)
		}
	}

	return total
}
