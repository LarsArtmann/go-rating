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
	t.Parallel()

	cases := []struct {
		name                              string
		record                            func(*Dataset[string])
		wantGames, wantX, wantY, wantTies int
	}{
		{"Add counts a win", func(d *Dataset[string]) { d.Add("x", "y") }, 1, 1, 0, 0},
		{"AddTie counts a tie", func(d *Dataset[string]) { d.AddTie("x", "y") }, 1, 0, 0, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := NewDataset[string]()
			tc.record(data)

			xWins, yWins, ties := pairCounts(data, "x", "y")
			if data.Games() != tc.wantGames || xWins != float64(tc.wantX) || yWins != float64(tc.wantY) ||
				ties != float64(tc.wantTies) {
				t.Errorf(
					"games %d, wins %v and %v, ties %v; want %d, %d, %d, %d",
					data.Games(),
					xWins,
					yWins,
					ties,
					tc.wantGames,
					tc.wantX,
					tc.wantY,
					tc.wantTies,
				)
			}
		})
	}

	t.Run("Competitors keeps first-seen order", func(t *testing.T) {
		t.Parallel()

		data := pairDataset(3, 2, 6)
		if got, want := fmt.Sprint(data.Competitors()), "[a b]"; got != want || data.Games() != 11 {
			t.Errorf("Competitors() = %s and Games() = %d, want %s and 11", got, data.Games(), want)
		}
	})
}

func TestFit_TwoCompetitors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ w, l, t int }{{4, 1, 2}, {3, 2, 6}} {
		t.Run(fmt.Sprintf("(%d,%d,%d)", tc.w, tc.l, tc.t), func(t *testing.T) {
			t.Parallel()

			result := fit(t, pairDataset(tc.w, tc.l, tc.t))
			half := math.Log(float64(tc.w)/float64(tc.l)) / 2
			assertClose(t, "ability of a", result.Skills["a"].Ability, half, fitTolerance)
			assertClose(t, "ability of b", result.Skills["b"].Ability, -half, fitTolerance)
			assertClose(t, "tie parameter", result.Tie, float64(tc.t)/math.Sqrt(float64(tc.w*tc.l)), fitTolerance)
		})
	}
}

func TestFit_NoTiesIsBradleyTerry(t *testing.T) {
	t.Parallel()

	// The Bradley-Terry fit of three wins to one is ln(3)/2 and -ln(3)/2, centred like the Davidson abilities.
	result := fit(t, pairDataset(3, 1, 0))
	assertClose(t, "ability of a", result.Skills["a"].Ability, math.Log(3)/2, fitTolerance)
	assertClose(t, "ability of b", result.Skills["b"].Ability, -math.Log(3)/2, fitTolerance)

	if result.Tie != 0 {
		t.Errorf("tie parameter = %v, want 0", result.Tie)
	}
}

func TestFit_Rejects(t *testing.T) {
	t.Parallel()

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
			t.Parallel()

			if _, err := Fit(c.data, c.opts...); !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestLogLikelihood(t *testing.T) {
	t.Parallel()

	decided := pairDataset(3, 1, 0)
	fitted := fit(t, decided)
	a, b := fitted.Skills["a"], fitted.Skills["b"]
	// A tie parameter of zero is usable: the tie-free fit's likelihood is the hand-summed logarithms of its win probabilities.
	probabilities := 3*math.Log(WinProbability(a, b, 0)) + math.Log(WinProbability(b, a, 0))

	t.Run("three wins to one", func(t *testing.T) {
		t.Parallel()

		assertClose(t, "sum of win probabilities", probabilities, 3*math.Log(3.0/4)+math.Log(1.0/4), tolerance)
	})
	t.Run("tie-free fit evaluates", func(t *testing.T) {
		t.Parallel()

		assertClose(t, "log-likelihood", logLik(t, fitted, decided), probabilities, tolerance)
	})
	t.Run("hand-written evaluation", func(t *testing.T) {
		t.Parallel()

		result := fit(t, fourWay)
		assertClose(t, "log-likelihood", logLik(t, result, fourWay), handLikelihood(fourWay, result), 1e-12)
	})
	t.Run("negative tie parameter", func(t *testing.T) {
		t.Parallel()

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
		t.Parallel()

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
	t.Parallel()

	for _, tc := range []struct{ a, b, tie float64 }{
		{0, 0, 1}, {math.Ln2, -math.Ln2, 0.5}, {2.5, -1.25, 1.75}, {-3, 4, 0.01}, {1, 1, 10},
	} {
		t.Run(fmt.Sprintf("%v,%v,%v", tc.a, tc.b, tc.tie), func(t *testing.T) {
			t.Parallel()

			x, y := Skill{Ability: tc.a}, Skill{Ability: tc.b}
			total := WinProbability(x, y, tc.tie) + WinProbability(y, x, tc.tie) + TieProbability(x, y, tc.tie)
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
