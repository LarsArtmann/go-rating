// This file checks that a Plackett-Luce fit is a maximum: the likelihood never falls during the iteration, and an independent optimizer reaches the same abilities.

package plackettluce

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/fit"
)

func TestFit_Maximum(t *testing.T) {
	t.Parallel()

	cases := map[string][][]string{"full rankings": fourRankings, "partial rankings": partialRankings}
	for name, rankings := range cases {
		t.Run("score equations/"+name, func(t *testing.T) {
			t.Parallel()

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
	t.Parallel()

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
	t.Helper()

	skills, err := Fit(data, MaxIterations(limit))
	if err != nil && !errors.Is(err, ErrNoConvergence) {
		t.Fatalf("Fit with %d updates: %v", limit, err)
	}

	if err != nil {
		skills = map[string]Skill{}
		_, rankings, wins, _ := prepared(data)
		settings := fit.Default()
		settings.MaxIterations = limit
		worths, _ := settings.Iterate(len(wins), func(worths []float64) float64 { return step(rankings, wins, worths) })

		for competitor, skill := range fit.By(data.Competitors(), fit.Abilities(worths), ability) {
			skills[competitor] = skill
		}
	}

	return must(LogLikelihood(skills, data))
}

func checkOptimizer(t *testing.T) {
	t.Parallel()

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
