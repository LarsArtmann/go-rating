// This file checks that a Bradley-Terry fit is a maximum: the score equations hold, the likelihood never falls when abilities are truncated, and an independent optimizer reaches the same abilities.

package bradleyterry

import (
	"errors"
	"math"
	"testing"
)

func truncatedSkills(
	t *testing.T,
	data *Dataset[string],
	competitors []string,
	played [][]float64,
	won []float64,
	updates int,
) map[string]Skill {
	t.Helper()

	if skills, err := Fit(data, MaxIterations(updates)); err == nil {
		return skills
	} else if !errors.Is(err, ErrNoConvergence) {
		t.Fatalf("Fit with MaxIterations(%d): %v", updates, err)
	}

	worths := []float64{1, 1, 1, 1}
	for range updates {
		updated := make([]float64, len(worths))
		for i, worth := range worths {
			denominator := 0.0
			for j, opponent := range worths {
				denominator += played[i][j] / (worth + opponent)
			}

			updated[i] = won[i] / denominator
		}

		worths = updated
	}

	logs := make([]float64, len(worths))
	for i, worth := range worths {
		logs[i] = math.Log(worth)
	}

	return skillsFromLogs(competitors, logs)
}

// gradientAscent climbs the log-likelihood over log-worths from zero with a
// decreasing step until the gradient norm drops below 1e-10.
func gradientAscent(t *testing.T, games [][2]string, competitors []string) map[string]Skill {
	t.Helper()

	played, won := matrices(games, competitors)

	logs := make([]float64, len(competitors))
	for iteration := 0; ; iteration++ {
		gradient, norm := make([]float64, len(logs)), 0.0
		for i, logit := range logs {
			worth := math.Exp(logit)

			gradient[i] = won[i]
			for j := range gradient {
				opponent := math.Exp(logs[j])
				gradient[i] -= played[i][j] * worth / (worth + opponent)
			}

			norm += gradient[i] * gradient[i]
		}

		if norm = math.Sqrt(norm); norm < 1e-10 {
			return skillsFromLogs(competitors, logs)
		}

		if iteration >= 1000000 {
			t.Fatal("gradient ascent did not converge")
		}

		step := 0.2 / (1 + float64(iteration)/200)
		for i := range logs {
			logs[i] += step * gradient[i]
		}
	}
}

func TestFit_Maximum(t *testing.T) {
	t.Parallel()

	t.Run("score equations hold", testScoreEquations)
	t.Run("truncated fits never lose likelihood", testTruncatedLikelihoods)
	t.Run("agrees with independent gradient ascent", testGradientAscent)
}

func testScoreEquations(t *testing.T) {
	t.Parallel()

	_, competitors, skills := fittedFour(t)

	played, won := matrices(fourCompetitorGames, competitors)
	for i, competitor := range competitors {
		expected := 0.0
		for j, opponent := range competitors {
			expected += played[i][j] * WinProbability(skills[competitor], skills[opponent])
		}

		if math.Abs(won[i]-expected) > testTolerance {
			t.Errorf("%s: %v wins but score equation gives %v", competitor, won[i], expected)
		}
	}
}

func testTruncatedLikelihoods(t *testing.T) {
	t.Parallel()

	data, competitors, fitted := fittedFour(t)
	played, won := matrices(fourCompetitorGames, competitors)
	best, _ := LogLikelihood(fitted, data)
	previous := math.Inf(-1)

	for _, updates := range []int{1, 2, 3, 5, 10, 20} {
		skills := truncatedSkills(t, data, competitors, played, won, updates)

		value, _ := LogLikelihood(skills, data)
		if value < previous-testTolerance || value > best+testTolerance {
			t.Errorf("%d updates: log-likelihood %v outside [%v, %v]", updates, value, previous, best)
		}

		previous = value
	}
}

func testGradientAscent(t *testing.T) {
	t.Parallel()

	_, competitors, fitted := fittedFour(t)

	climbed := gradientAscent(t, fourCompetitorGames, competitors)
	for _, competitor := range competitors {
		if math.Abs(climbed[competitor].Ability-fitted[competitor].Ability) > 1e-6 {
			t.Errorf("%s: ascent %v, Fit %v", competitor, climbed[competitor].Ability, fitted[competitor].Ability)
		}
	}
}
