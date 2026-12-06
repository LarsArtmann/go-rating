package davidson

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
)

const (
	tolerance    = 1e-9 // agreement asked of exact values
	fitTolerance = 1e-6 // agreement the fit reaches on closed forms; it stops a few 1e-9 to 1e-7 short of them
	stepFraction = 0.2  // fraction of the gradient the independent optimizer takes as its step
)

func build(decided, tied [][2]string) *Dataset[string] {
	data := NewDataset[string]()
	for _, game := range decided {
		data.Add(game[0], game[1])
	}

	for _, pair := range tied {
		data.AddTie(pair[0], pair[1])
	}

	return data
}

func pairDataset(w, l, t int) *Dataset[string] {
	ab, ba := [][2]string{{"a", "b"}}, [][2]string{{"b", "a"}}

	return build(append(slices.Repeat(ab, w), slices.Repeat(ba, l)...), slices.Repeat(ab, t))
}

var fourWay = build(
	[][2]string{{"a", "b"}, {"a", "b"}, {"b", "c"}, {"c", "b"}, {"c", "d"}, {"d", "c"}, {"d", "a"}, {"b", "d"}},
	[][2]string{{"a", "c"}, {"b", "d"}, {"a", "b"}},
)

func pairCounts(data *Dataset[string], a, b string) (float64, float64, float64) {
	return float64(data.counts[a][b]), float64(data.counts[b][a]), float64(data.ties[a][b])
}

func fit(t *testing.T, data *Dataset[string]) Result[string] {
	t.Helper()

	result, err := Fit(data)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func logLik(t *testing.T, result Result[string], data *Dataset[string]) float64 {
	t.Helper()

	value, err := LogLikelihood(result, data)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func assertClose(t *testing.T, what string, got, want, tol float64) {
	t.Helper()

	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestDataset(t *testing.T) {
	cases := []struct {
		name                              string
		record                            func(*Dataset[string])
		wantGames, wantX, wantY, wantTies int
	}{
		{"Add counts a win", func(d *Dataset[string]) { d.Add("x", "y") }, 1, 1, 0, 0},
		{"AddTie counts a tie", func(d *Dataset[string]) { d.AddTie("x", "y") }, 1, 0, 0, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := NewDataset[string]()
			c.record(data)

			x, y, ties := pairCounts(data, "x", "y")
			if data.Games() != c.wantGames || x != float64(c.wantX) || y != float64(c.wantY) ||
				ties != float64(c.wantTies) {
				t.Errorf(
					"games %d, wins %v and %v, ties %v; want %d, %d, %d, %d",
					data.Games(),
					x,
					y,
					ties,
					c.wantGames,
					c.wantX,
					c.wantY,
					c.wantTies,
				)
			}
		})
	}

	t.Run("Competitors keeps first-seen order", func(t *testing.T) {
		data := pairDataset(3, 2, 6)
		if got, want := fmt.Sprint(data.Competitors()), "[a b]"; got != want || data.Games() != 11 {
			t.Errorf("Competitors() = %s and Games() = %d, want %s and 11", got, data.Games(), want)
		}
	})
}

func TestFit_TwoCompetitors(t *testing.T) {
	for _, c := range []struct{ w, l, t int }{{4, 1, 2}, {3, 2, 6}} {
		t.Run(fmt.Sprintf("(%d,%d,%d)", c.w, c.l, c.t), func(t *testing.T) {
			result := fit(t, pairDataset(c.w, c.l, c.t))
			half := math.Log(float64(c.w)/float64(c.l)) / 2
			assertClose(t, "ability of a", result.Skills["a"].Ability, half, fitTolerance)
			assertClose(t, "ability of b", result.Skills["b"].Ability, -half, fitTolerance)
			assertClose(t, "tie parameter", result.Tie, float64(c.t)/math.Sqrt(float64(c.w*c.l)), fitTolerance)
		})
	}
}

func TestFit_NoTiesIsBradleyTerry(t *testing.T) {
	// The Bradley-Terry fit of three wins to one is ln(3)/2 and -ln(3)/2, centred like the Davidson abilities.
	result := fit(t, pairDataset(3, 1, 0))
	assertClose(t, "ability of a", result.Skills["a"].Ability, math.Log(3)/2, fitTolerance)
	assertClose(t, "ability of b", result.Skills["b"].Ability, -math.Log(3)/2, fitTolerance)

	if result.Tie != 0 {
		t.Errorf("tie parameter = %v, want 0", result.Tie)
	}
}

// gradient returns the derivatives of the log-likelihood by every ability and by the logarithm of the tie parameter; z holds the abilities followed by that logarithm. Each component is exactly the left minus the right of one maximum-likelihood equation.
func gradient(data *Dataset[string], at map[string]int, z []float64) []float64 {
	names := make([]string, len(at))
	for name, i := range at {
		names[i] = name
	}

	grad := make([]float64, len(z))
	for i, a := range names {
		for j := i + 1; j < len(names); j++ {
			wij, wji, tij := pairCounts(data, a, names[j])
			vi, vj, tieTerm := math.Exp(z[i]), math.Exp(z[j]), math.Exp(z[len(names)]+(z[i]+z[j])/2)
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

	z := make([]float64, len(at)+1)
	for range 100000 {
		grad := gradient(data, at, z)
		norm := 0.0

		for i, value := range grad {
			z[i] += stepFraction * value
			norm += value * value
		}

		if math.Sqrt(norm) < 1e-10 {
			return z
		}
	}

	return z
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

	z := ascend(fourWay)

	shift := 0.0
	for _, ability := range z[:len(z)-1] {
		shift += ability / float64(len(z)-1)
	}

	for i, name := range fourWay.Competitors() {
		assertClose(t, "optimizer ability of "+name, z[i]-shift, result.Skills[name].Ability, 1e-6)
	}

	assertClose(t, "optimizer tie parameter", math.Exp(z[len(z)-1]), result.Tie, 1e-6)
}

// checkPartialFits runs the iteration Fit uses for 1 to 20 updates. With the default tolerance Fit reports ErrNoConvergence for every one of these limits on this dataset, so the partial values are read from the iteration itself.
func checkPartialFits(t *testing.T, full float64) {
	t.Helper()

	previous := math.Inf(-1)

	for k := 1; k <= 20; k++ {
		c, _ := prepared(fourWay) // fourWay is valid; the fit above already checked it
		roots, tie, _ := c.iterate(fitter{tolerance: defaultTolerance, maxIterations: k})

		ll := c.logLikelihood(roots, tie)
		if ll < previous-1e-12 {
			t.Errorf("log-likelihood fell from %v to %v after %d updates", previous, ll, k)
		}

		if ll > full+1e-9 {
			t.Errorf("%d updates give %v, above the full fit's %v", k, ll, full)
		}

		previous = ll
	}

	for _, k := range []int{1, 2, 3, 5, 10, 20} {
		if _, err := Fit(fourWay, MaxIterations(k)); !errors.Is(err, ErrNoConvergence) {
			t.Errorf("MaxIterations(%d): got %v, want ErrNoConvergence", k, err)
		}
	}
}

func TestFit_Maximum(t *testing.T) {
	result := fit(t, fourWay)
	t.Run("likelihood equations hold", func(t *testing.T) {
		z := []float64{
			result.Skills["a"].Ability,
			result.Skills["b"].Ability,
			result.Skills["c"].Ability,
			result.Skills["d"].Ability,
			math.Log(result.Tie),
		}
		for i, residual := range gradient(fourWay, positions(fourWay), z) {
			assertClose(t, fmt.Sprintf("likelihood equation %d", i), residual, 0, 1e-8)
		}
	})
	t.Run(
		"partial fits never lower the likelihood",
		func(t *testing.T) { checkPartialFits(t, logLik(t, result, fourWay)) },
	)
	t.Run("agrees with an independent optimizer", func(t *testing.T) { checkOptimizer(t, result) })
	t.Run("beats the equal model", func(t *testing.T) {
		equal := Result[string]{Skills: map[string]Skill{"a": {}, "b": {}, "c": {}, "d": {}}, Tie: 1}
		if full, baseline := logLik(t, result, fourWay), logLik(t, equal, fourWay); full <= baseline {
			t.Errorf("log-likelihood %v does not beat the equal model's %v", full, baseline)
		}
	})
}

func TestFit_Rejects(t *testing.T) {
	cases := []struct {
		name string
		data *Dataset[string]
		opts []Option
		want error
	}{
		{"no games", NewDataset[string](), nil, ErrNoGames},
		{"self comparison through Add", build([][2]string{{"a", "a"}}, nil), nil, ErrSelfComparison},
		{"self comparison through AddTie", build(nil, [][2]string{{"b", "b"}}), nil, ErrSelfComparison},
		{"two separate pairs", build([][2]string{{"a", "b"}, {"c", "d"}}, nil), nil, ErrDisconnected},
		{
			"never wins or ties",
			build([][2]string{{"a", "b"}, {"a", "c"}, {"b", "c"}}, [][2]string{{"a", "b"}}),
			nil,
			ErrNoFiniteEstimate,
		},
		{
			"never loses or ties",
			build([][2]string{{"a", "b"}, {"a", "c"}}, [][2]string{{"b", "c"}}),
			nil,
			ErrNoFiniteEstimate,
		},
		{"iteration limit of 1", fourWay, []Option{MaxIterations(1)}, ErrNoConvergence},
		{"iteration limit of 0", fourWay, []Option{MaxIterations(0)}, ErrInvalidOption},
		{"tolerance 0", fourWay, []Option{Tolerance(0)}, ErrInvalidOption},
		{"tolerance 1", fourWay, []Option{Tolerance(1)}, ErrInvalidOption},
		{"tolerance NaN", fourWay, []Option{Tolerance(math.NaN())}, ErrInvalidOption},
		{"tolerance infinity", fourWay, []Option{Tolerance(math.Inf(1))}, ErrInvalidOption},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Fit(c.data, c.opts...); !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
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

func TestLogLikelihood(t *testing.T) {
	decided := pairDataset(3, 1, 0)
	fitted := fit(t, decided)
	a, b := fitted.Skills["a"], fitted.Skills["b"]
	// A tie parameter of zero is usable: the tie-free fit's likelihood is the hand-summed logarithms of its win probabilities.
	probabilities := 3*math.Log(WinProbability(a, b, 0)) + math.Log(WinProbability(b, a, 0))

	t.Run("three wins to one", func(t *testing.T) {
		assertClose(t, "sum of win probabilities", probabilities, 3*math.Log(3.0/4)+math.Log(1.0/4), tolerance)
	})
	t.Run("tie-free fit evaluates", func(t *testing.T) {
		assertClose(t, "log-likelihood", logLik(t, fitted, decided), probabilities, tolerance)
	})
	t.Run("hand-written evaluation", func(t *testing.T) {
		result := fit(t, fourWay)
		assertClose(t, "log-likelihood", logLik(t, result, fourWay), handLikelihood(fourWay, result), 1e-12)
	})
	t.Run("negative tie parameter", func(t *testing.T) {
		if _, err := LogLikelihood(
			Result[string]{Skills: fitted.Skills, Tie: -1},
			decided,
		); !errors.Is(
			err,
			ErrInvalidOption,
		) {
			t.Errorf("got %v, want ErrInvalidOption", err)
		}
	})
	t.Run("skill missing", func(t *testing.T) {
		if _, err := LogLikelihood(
			Result[string]{Skills: map[string]Skill{"a": fitted.Skills["a"]}, Tie: 1},
			decided,
		); !errors.Is(
			err,
			ErrMissingSkill,
		) {
			t.Errorf("got %v, want ErrMissingSkill", err)
		}
	})
}

func TestProbabilities(t *testing.T) {
	for _, c := range []struct{ a, b, tie float64 }{
		{0, 0, 1}, {math.Ln2, -math.Ln2, 0.5}, {2.5, -1.25, 1.75}, {-3, 4, 0.01}, {1, 1, 10},
	} {
		t.Run(fmt.Sprintf("%v,%v,%v", c.a, c.b, c.tie), func(t *testing.T) {
			x, y := Skill{Ability: c.a}, Skill{Ability: c.b}
			total := WinProbability(x, y, c.tie) + WinProbability(y, x, c.tie) + TieProbability(x, y, c.tie)
			assertClose(t, "sum of probabilities", total, 1, 1e-12)
		})
	}

	t.Run("Elo", func(t *testing.T) {
		assertClose(t, "Elo(0)", Elo(Skill{}), 1500, tolerance)
		assertClose(t, "Elo(ln 10)", Elo(Skill{Ability: math.Ln10}), 1900, tolerance)
	})
}

func Example() {
	result, err := Fit(pairDataset(4, 1, 2))
	if err != nil {
		panic(err)
	}

	fmt.Printf("a %.4f b %.4f tie %.4f\n", result.Skills["a"].Ability, result.Skills["b"].Ability, result.Tie)
	// Output: a 0.6931 b -0.6931 tie 1.0000
}
