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
	cases := map[string]struct {
		rankings    [][]string
		invalid     []string // ranking to add after rankings; nil adds none
		competitors []string
	}{
		"count and first-seen order": {[][]string{{"c", "a"}, {"a", "b"}, {"c", "a"}}, nil, []string{"c", "a", "b"}},
		"too short":                  {[][]string{{"a", "b"}}, []string{"a"}, []string{"a", "b"}},
		"repeated competitor":        {[][]string{{"a", "b"}}, []string{"a", "b", "a"}, []string{"a", "b"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			data := dataset(c.rankings)
			if err := data.AddRanking(c.invalid); c.invalid != nil && !errors.Is(err, ErrInvalidRanking) {
				t.Errorf("AddRanking(%v) error = %v, want ErrInvalidRanking", c.invalid, err)
			}

			if data.Rankings() != len(c.rankings) || !slices.Equal(data.Competitors(), c.competitors) {
				t.Errorf(
					"got %d rankings of %v, want %d rankings of %v",
					data.Rankings(),
					data.Competitors(),
					len(c.rankings),
					c.competitors,
				)
			}
		})
	}
}

func TestFit_TwoCompetitors(t *testing.T) {
	half := math.Log(3) / 2

	skills := must(Fit(dataset(threeToOne)))
	for name, want := range map[string]float64{"a": half, "b": -half} {
		if math.Abs(skills[name].Ability-want) > tol {
			t.Errorf("ability of %s = %v, want %v", name, skills[name].Ability, want)
		}
	}
}

func TestFit_Symmetric(t *testing.T) {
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
			for competitor, skill := range must(Fit(dataset(rankings))) {
				if math.Abs(skill.Ability) > tol {
					t.Errorf("ability of %s = %v, want 0", competitor, skill.Ability)
				}
			}
		})
	}
}

func TestFit_Maximum(t *testing.T) {
	cases := map[string][][]string{"full rankings": fourRankings, "partial rankings": partialRankings}
	for name, rankings := range cases {
		t.Run("score equations/"+name, func(t *testing.T) {
			skills := must(Fit(dataset(rankings)))
			for competitor, skill := range skills {
				if math.IsInf(skill.Ability, 0) || math.IsNaN(skill.Ability) {
					t.Fatalf("ability of %s is %v", competitor, skill.Ability)
				}
			}

			if gap := norm(gradient(rankings, skills)); gap > 1e-8 {
				t.Errorf("gradient norm at the fit is %v, want at most 1e-8", gap)
			}
		})
	}

	t.Run("iteration limit", checkMonotoneLikelihoods)
	t.Run("independent optimizer", checkOptimizer)
}

// checkMonotoneLikelihoods checks that fits stopped after more updates never score less.
func checkMonotoneLikelihoods(t *testing.T) {
	data := dataset(fourRankings)
	full := must(LogLikelihood(must(Fit(data)), data))
	previous := math.Inf(-1)

	for _, limit := range []int{1, 2, 3, 5, 10, 20} {
		value := truncatedLikelihood(t, data, limit)
		if value < previous {
			t.Errorf("%d updates: log-likelihood %v is below %v of fewer updates", limit, value, previous)
		}

		if value > full {
			t.Errorf("%d updates: log-likelihood %v is above the full fit's %v", limit, value, full)
		}

		previous = value
	}
}

// truncatedLikelihood returns the log-likelihood of a fit allowed at most limit
// updates; one stopped at the limit returns no skills, so its worths come from the update rule Fit runs before reporting the error.
func truncatedLikelihood(t *testing.T, data *Dataset[string], limit int) float64 {
	skills, err := Fit(data, MaxIterations(limit))
	if err != nil && !errors.Is(err, ErrNoConvergence) {
		t.Fatalf("Fit with %d updates: %v", limit, err)
	}

	if err != nil {
		skills = map[string]Skill{}
		_, rankings, wins, _ := prepared(data)
		worths, _ := (&fitter{defaultTolerance, limit}).iterate(rankings, wins)

		logs := abilities(worths)
		for i, competitor := range data.Competitors() {
			skills[competitor] = Skill{Ability: logs[i]}
		}
	}

	return must(LogLikelihood(skills, data))
}

func checkOptimizer(t *testing.T) {
	skills, optimizer := must(Fit(dataset(fourRankings))), ascend(fourRankings)
	if norm(gradient(fourRankings, optimizer)) >= 1e-10 {
		t.Fatal("the optimizer did not reach a gradient norm below 1e-10")
	}

	for competitor, ability := range optimizer {
		if math.Abs(skills[competitor].Ability-ability.Ability) > 1e-6 {
			t.Errorf(
				"ability of %s = %v, the optimizer says %v",
				competitor,
				skills[competitor].Ability,
				ability.Ability,
			)
		}
	}
}

func TestFit_Rejects(t *testing.T) {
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
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Fit(dataset(c.rankings), c.options...)
			if !errors.Is(err, c.want) {
				t.Errorf("Fit error = %v, want %v", err, c.want)
			}
		})
	}
}

func TestLogLikelihood(t *testing.T) {
	twoData, fourData := dataset(threeToOne), dataset(fourRankings)
	twoSkills, fourSkills := must(Fit(twoData)), must(Fit(fourData))

	cases := map[string]struct{ got, want, epsilon float64 }{
		"two-competitor value": {must(LogLikelihood(twoSkills, twoData)), 3*math.Log(3.0/4) + math.Log(1.0/4), tol},
		"hand-written formula": {must(LogLikelihood(fourSkills, fourData)), logLik(fourRankings, fourSkills), 1e-12},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if math.Abs(c.got-c.want) > c.epsilon {
				t.Errorf("log-likelihood = %v, want %v", c.got, c.want)
			}
		})
	}

	t.Run("fitted beats equal", func(t *testing.T) {
		if must(
			LogLikelihood(fourSkills, fourData),
		) <= must(
			LogLikelihood(map[string]Skill{"a": {}, "b": {}, "c": {}, "d": {}}, fourData),
		) {
			t.Error("the fitted skills do not score above equal skills")
		}
	})
	t.Run("missing skill", func(t *testing.T) {
		if _, err := LogLikelihood(map[string]Skill{"a": {}}, fourData); !errors.Is(err, ErrMissingSkill) {
			t.Errorf("LogLikelihood error = %v, want ErrMissingSkill", err)
		}
	})
}

func TestConverters(t *testing.T) {
	cases := []struct{ winner, loser, probability, elo float64 }{
		{0, 0, 0.5, 1500}, {math.Log(10), 0, 10.0 / 11.0, 1900}, {-2, 1, 1 / (1 + math.Exp(3)), 1500 - 800/math.Ln10},
	}
	for _, c := range cases {
		if got := WinProbability(Skill{Ability: c.winner}, Skill{Ability: c.loser}); math.Abs(got-c.probability) > tol {
			t.Errorf("WinProbability(%v over %v) = %v, want %v", c.winner, c.loser, got, c.probability)
		}

		if got := Elo(Skill{Ability: c.winner}); math.Abs(got-c.elo) > tol {
			t.Errorf("Elo(%v) = %v, want %v", c.winner, got, c.elo)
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

func worthSum(ranking []string, from int, theta map[string]Skill) float64 {
	total := 0.0
	for _, below := range ranking[from:] {
		total += math.Exp(theta[below].Ability)
	}

	return total
}

// gradient is the derivative of the log-likelihood by the log-worths: per
// competitor its appearances minus the score equation's right-hand side.
func gradient(rankings [][]string, theta map[string]Skill) map[string]Skill {
	g := map[string]Skill{}

	for _, ranking := range rankings {
		for position, competitor := range ranking {
			g[competitor] = Skill{Ability: g[competitor].Ability + 1}
			for l := 0; l <= position; l++ {
				g[competitor] = Skill{
					Ability: g[competitor].Ability - math.Exp(theta[competitor].Ability)/worthSum(ranking, l, theta),
				}
			}
		}
	}

	return g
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

func norm(g map[string]Skill) float64 {
	total := 0.0
	for _, gi := range g {
		total += gi.Ability * gi.Ability
	}

	return math.Sqrt(total)
}

// ascend runs gradient ascent from equal skills, shrinking its step by 0.9999 per move.
func ascend(rankings [][]string) map[string]Skill {
	theta := map[string]Skill{}

	for _, ranking := range rankings {
		for _, competitor := range ranking {
			theta[competitor] = Skill{}
		}
	}

	step := 0.1

	for range 100000 {
		g := gradient(rankings, theta)
		if norm(g) < 1e-10 {
			break
		}

		for competitor, gi := range g {
			theta[competitor] = Skill{Ability: theta[competitor].Ability + step*gi.Ability}
		}

		step *= 0.9999
	}

	return centre(theta)
}

func centre(theta map[string]Skill) map[string]Skill {
	mean := 0.0
	for _, skill := range theta {
		mean += skill.Ability
	}

	for competitor, skill := range theta {
		theta[competitor] = Skill{Ability: skill.Ability - mean/float64(len(theta))}
	}

	return theta
}
