package plackettluce

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
)

// tol is the largest absolute difference two numbers may have and still pass.
const tol = 1e-9

var threeToOne = [][]string{{"a", "b"}, {"a", "b"}, {"a", "b"}, {"b", "a"}} // a over b three times, b over a once

var fourRankings = [][]string{
	{"a", "b", "c", "d"},
	{"b", "a", "d", "c"},
	{"c", "d", "a", "b"},
	{"d", "c", "b", "a"},
	{"a", "c", "b", "d"},
	{"b", "d", "c", "a"},
	{"c", "a", "d", "b"},
}

var partialRankings = [][]string{{"a", "c"}, {"b", "d"}, {"d", "a"}, {"c", "b"}, {"b", "a"}, {"d", "c"}}

func dataset(rankings [][]string) *Dataset[string] {
	data := NewDataset[string]()
	for _, order := range rankings {
		_ = data.AddRanking(order)
	}

	return data
}

func must[V any](value V, err error) V {
	if err != nil {
		panic(err)
	}

	return value
}

func TestDataset(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		rankings    [][]string
		invalid     []string // ranking to add after rankings; nil adds none
		competitors []string
	}{
		"count and first-seen order": {[][]string{{"c", "a"}, {"a", "b"}, {"c", "a"}}, nil, []string{"c", "a", "b"}},
		"too short":                  {[][]string{{"a", "b"}}, []string{"a"}, []string{"a", "b"}},
		"repeated competitor":        {[][]string{{"a", "b"}}, []string{"a", "b", "a"}, []string{"a", "b"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data := dataset(tc.rankings)
			if err := data.AddRanking(tc.invalid); tc.invalid != nil && !errors.Is(err, ErrInvalidRanking) {
				t.Errorf("AddRanking(%v) error = %v, want ErrInvalidRanking", tc.invalid, err)
			}

			if data.Rankings() != len(tc.rankings) || !slices.Equal(data.Competitors(), tc.competitors) {
				t.Errorf(
					"got %d rankings of %v, want %d rankings of %v",
					data.Rankings(),
					data.Competitors(),
					len(tc.rankings),
					tc.competitors,
				)
			}
		})
	}
}

func TestFit_TwoCompetitors(t *testing.T) {
	t.Parallel()

	half := math.Log(3) / 2

	skills := must(Fit(dataset(threeToOne)))
	for name, want := range map[string]float64{"a": half, "b": -half} {
		if math.Abs(skills[name].Ability-want) > tol {
			t.Errorf("ability of %s = %v, want %v", name, skills[name].Ability, want)
		}
	}
}

func TestFit_Symmetric(t *testing.T) {
	t.Parallel()

	cases := map[string][][]string{
		"two competitors": {{"a", "b"}, {"b", "a"}},
		"three competitors": {
			{"a", "b", "c"},
			{"a", "c", "b"},
			{"b", "a", "c"},
			{"b", "c", "a"},
			{"c", "a", "b"},
			{"c", "b", "a"},
		},
	}
	for name, rankings := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for competitor, skill := range must(Fit(dataset(rankings))) {
				if math.Abs(skill.Ability) > tol {
					t.Errorf("ability of %s = %v, want 0", competitor, skill.Ability)
				}
			}
		})
	}
}

func TestFit_Rejects(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		rankings [][]string
		options  []Option
		want     error
	}{
		"no rankings": {nil, nil, ErrNoRankings},
		"never first": {[][]string{{"a", "b"}, {"b", "a"}, {"b", "c"}}, nil, ErrNeverFirst},
		"never loses": {
			[][]string{{"a", "b"}, {"a", "c"}, {"b", "d"}, {"c", "d"}, {"d", "b"}},
			nil,
			ErrNoFiniteEstimate,
		},
		"iteration limit":      {fourRankings, []Option{MaxIterations(1)}, ErrNoConvergence},
		"zero tolerance":       {fourRankings, []Option{Tolerance(0)}, ErrInvalidOption},
		"unit tolerance":       {fourRankings, []Option{Tolerance(1)}, ErrInvalidOption},
		"NaN tolerance":        {fourRankings, []Option{Tolerance(math.NaN())}, ErrInvalidOption},
		"infinite tolerance":   {fourRankings, []Option{Tolerance(math.Inf(1))}, ErrInvalidOption},
		"zero iteration limit": {fourRankings, []Option{MaxIterations(0)}, ErrInvalidOption},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Fit(dataset(tc.rankings), tc.options...)
			if !errors.Is(err, tc.want) {
				t.Errorf("Fit error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestLogLikelihood(t *testing.T) {
	t.Parallel()

	twoData, fourData := dataset(threeToOne), dataset(fourRankings)
	twoSkills, fourSkills := must(Fit(twoData)), must(Fit(fourData))

	cases := map[string]struct{ got, want, epsilon float64 }{
		"two-competitor value": {must(LogLikelihood(twoSkills, twoData)), 3*math.Log(3.0/4) + math.Log(1.0/4), tol},
		"hand-written formula": {must(LogLikelihood(fourSkills, fourData)), logLik(fourRankings, fourSkills), 1e-12},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if math.Abs(c.got-c.want) > c.epsilon {
				t.Errorf("log-likelihood = %v, want %v", c.got, c.want)
			}
		})
	}

	t.Run("fitted beats equal", func(t *testing.T) {
		t.Parallel()

		if must(
			LogLikelihood(fourSkills, fourData),
		) <= must(
			LogLikelihood(map[string]Skill{"a": {}, "b": {}, "c": {}, "d": {}}, fourData),
		) {
			t.Error("the fitted skills do not score above equal skills")
		}
	})
	t.Run("missing skill", func(t *testing.T) {
		t.Parallel()

		if _, err := LogLikelihood(map[string]Skill{"a": {}}, fourData); !errors.Is(err, ErrMissingSkill) {
			t.Errorf("LogLikelihood error = %v, want ErrMissingSkill", err)
		}
	})
}

func TestConverters(t *testing.T) {
	t.Parallel()

	cases := []struct{ winner, loser, probability, elo float64 }{
		{0, 0, 0.5, 1500}, {math.Log(10), 0, 10.0 / 11.0, 1900}, {-2, 1, 1 / (1 + math.Exp(3)), 1500 - 800/math.Ln10},
	}
	for _, tc := range cases {
		if got := WinProbability(
			Skill{Ability: tc.winner},
			Skill{Ability: tc.loser},
		); math.Abs(
			got-tc.probability,
		) > tol {
			t.Errorf("WinProbability(%v over %v) = %v, want %v", tc.winner, tc.loser, got, tc.probability)
		}

		if got := Elo(Skill{Ability: tc.winner}); math.Abs(got-tc.elo) > tol {
			t.Errorf("Elo(%v) = %v, want %v", tc.winner, got, tc.elo)
		}
	}
}

func Example() {
	skills, err := Fit(dataset(threeToOne))
	if err != nil {
		return
	}

	fmt.Printf("%.4f %.4f\n", skills["a"].Ability, skills["b"].Ability)
	// Output: 0.5493 -0.5493
}

func logLik(rankings [][]string, theta map[string]Skill) float64 {
	total := 0.0

	for _, ranking := range rankings {
		for l, competitor := range ranking {
			total += theta[competitor].Ability - math.Log(worthSum(ranking, l, theta))
		}
	}

	return total
}
