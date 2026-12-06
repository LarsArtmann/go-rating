package bradleyterry

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

const testTolerance = 1e-9

func datasetOf(games [][2]string) *Dataset[string] {
	data := NewDataset[string]()
	for _, game := range games {
		data.Add(game[0], game[1])
	}

	return data
}

// fourCompetitorGames: a-b 5-3, b-c 4-2, c-d 3-1, d-a 2-4, a-c 1-1, b-d 1-1; everyone wins and loses.
var fourCompetitorGames = [][2]string{
	{"a", "b"},
	{"a", "b"},
	{"a", "b"},
	{"a", "b"},
	{"a", "b"},
	{"b", "a"},
	{"b", "a"},
	{"b", "a"},
	{"b", "c"},
	{"b", "c"},
	{"b", "c"},
	{"b", "c"},
	{"c", "b"},
	{"c", "b"},
	{"c", "d"},
	{"c", "d"},
	{"c", "d"},
	{"d", "c"},
	{"d", "a"},
	{"d", "a"},
	{"a", "d"},
	{"a", "d"},
	{"a", "d"},
	{"a", "d"},
	{"a", "c"},
	{"c", "a"},
	{"b", "d"},
	{"d", "b"},
}

func matrices(games [][2]string, competitors []string) (played [][]float64, won []float64) {
	index := make(map[string]int, len(competitors))
	for i, competitor := range competitors {
		index[competitor] = i
	}

	played, won = make([][]float64, len(competitors)), make([]float64, len(competitors))
	for i := range played {
		played[i] = make([]float64, len(competitors))
	}

	for _, game := range games {
		winner, loser := index[game[0]], index[game[1]]
		played[winner][loser]++
		played[loser][winner]++
		won[winner]++
	}

	return played, won
}

func skillsFromLogs(competitors []string, logs []float64) map[string]Skill {
	total := 0.0
	for _, ability := range logs {
		total += ability
	}

	skills := make(map[string]Skill, len(competitors))
	for i, competitor := range competitors {
		skills[competitor] = Skill{Ability: logs[i] - total/float64(len(logs))}
	}

	return skills
}

func truncatedSkills(
	t *testing.T,
	data *Dataset[string],
	competitors []string,
	played [][]float64,
	won []float64,
	updates int,
) map[string]Skill {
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

func fittedFour(t *testing.T) (*Dataset[string], []string, map[string]Skill) {
	data := datasetOf(fourCompetitorGames)
	competitors := data.Competitors()

	skills, err := Fit(data)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	return data, competitors, skills
}

func TestDataset(t *testing.T) {
	tests := []struct {
		name        string
		games       [][2]string
		competitors []string
		gameTotal   int
	}{
		{"empty", nil, nil, 0},
		{"loser appears first", [][2]string{{"a", "b"}, {"c", "a"}, {"b", "c"}}, []string{"a", "b", "c"}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := datasetOf(tt.games)
			if got, want := data.Competitors(), tt.competitors; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("Competitors() = %v, want %v", got, want)
			}

			if got := data.Games(); got != tt.gameTotal {
				t.Errorf("Games() = %d, want %d", got, tt.gameTotal)
			}
		})
	}
}

func TestFit_TwoCompetitors(t *testing.T) {
	tests := []struct {
		name        string
		games       [][2]string
		wantAbility float64
	}{
		{"three to one", [][2]string{{"a", "b"}, {"a", "b"}, {"a", "b"}, {"b", "a"}}, math.Log(3) / 2},
		{"one win each", [][2]string{{"a", "b"}, {"b", "a"}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skills, err := Fit(datasetOf(tt.games))
			if err != nil {
				t.Fatalf("Fit: %v", err)
			}

			a, b := skills["a"].Ability, skills["b"].Ability
			if math.Abs(a-tt.wantAbility) > testTolerance || math.Abs(b+tt.wantAbility) > testTolerance ||
				math.Abs(a+b) > testTolerance {
				t.Errorf("abilities (%v, %v), want (%v, %v) centred at zero", a, b, tt.wantAbility, -tt.wantAbility)
			}
		})
	}
}

func TestFit_Symmetric(t *testing.T) {
	names := []string{"a", "b", "c", "d"}
	data := NewDataset[string]()

	for i, first := range names {
		for _, second := range names[i+1:] {
			data.Add(first, second)
			data.Add(second, first)
		}
	}

	skills, err := Fit(data)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	for _, name := range names {
		if got := skills[name].Ability; math.Abs(got) > testTolerance {
			t.Errorf("ability of %s = %v, want zero", name, got)
		}
	}
}

func TestFit_Maximum(t *testing.T) {
	t.Run("score equations hold", testScoreEquations)
	t.Run("truncated fits never lose likelihood", testTruncatedLikelihoods)
	t.Run("agrees with independent gradient ascent", testGradientAscent)
}

func testScoreEquations(t *testing.T) {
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
	_, competitors, fitted := fittedFour(t)

	climbed := gradientAscent(t, fourCompetitorGames, competitors)
	for _, competitor := range competitors {
		if math.Abs(climbed[competitor].Ability-fitted[competitor].Ability) > 1e-6 {
			t.Errorf("%s: ascent %v, Fit %v", competitor, climbed[competitor].Ability, fitted[competitor].Ability)
		}
	}
}

func TestFit_Rejects(t *testing.T) {
	tests := []struct {
		name    string
		data    *Dataset[string]
		options []Option
		want    error
	}{
		{"no games", NewDataset[string](), nil, ErrNoGames},
		{"self comparison", datasetOf([][2]string{{"a", "a"}}), nil, ErrSelfComparison},
		{"disconnected pairs", datasetOf([][2]string{{"a", "b"}, {"c", "d"}}), nil, ErrDisconnected},
		{"competitor never wins", datasetOf([][2]string{{"a", "b"}, {"a", "b"}}), nil, ErrNoFiniteEstimate},
		{"competitor never loses", datasetOf([][2]string{{"b", "a"}, {"b", "a"}}), nil, ErrNoFiniteEstimate},
		{"iteration limit one", datasetOf(fourCompetitorGames), []Option{MaxIterations(1)}, ErrNoConvergence},
		{"zero iterations", datasetOf(fourCompetitorGames), []Option{MaxIterations(0)}, ErrInvalidOption},
		{"zero tolerance", datasetOf(fourCompetitorGames), []Option{Tolerance(0)}, ErrInvalidOption},
		{"tolerance of one", datasetOf(fourCompetitorGames), []Option{Tolerance(1)}, ErrInvalidOption},
		{"nan tolerance", datasetOf(fourCompetitorGames), []Option{Tolerance(math.NaN())}, ErrInvalidOption},
		{"infinite tolerance", datasetOf(fourCompetitorGames), []Option{Tolerance(math.Inf(1))}, ErrInvalidOption},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Fit(tt.data, tt.options...); !errors.Is(err, tt.want) {
				t.Fatalf("Fit error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLogLikelihood(t *testing.T) {
	data := datasetOf([][2]string{{"a", "b"}, {"a", "b"}, {"a", "b"}, {"b", "a"}})
	fitted, _ := Fit(data)

	t.Run("fitted skills maximise the likelihood", func(t *testing.T) {
		fittedLL, _ := LogLikelihood(fitted, data)
		if want := 3*math.Log(3.0/4.0) + 1*math.Log(1.0/4.0); math.Abs(fittedLL-want) > testTolerance {
			t.Errorf("log-likelihood = %v, want %v", fittedLL, want)
		}

		equalLL, _ := LogLikelihood(map[string]Skill{"a": {}, "b": {}}, data)
		if fittedLL <= equalLL {
			t.Errorf("fitted %v not above equal skills %v", fittedLL, equalLL)
		}
	})
	t.Run("missing competitor", func(t *testing.T) {
		if _, err := LogLikelihood(map[string]Skill{"a": {}}, data); !errors.Is(err, ErrMissingSkill) {
			t.Errorf("error = %v, want %v", err, ErrMissingSkill)
		}
	})
}

func TestConverters(t *testing.T) {
	up, down := WinProbability(
		Skill{Ability: math.Log(3)},
		Skill{Ability: 0},
	), WinProbability(
		Skill{Ability: 0},
		Skill{Ability: math.Log(3)},
	)
	if math.Abs(up-0.75) > testTolerance || math.Abs(down-0.25) > testTolerance {
		t.Errorf("WinProbability = (%v, %v), want (0.75, 0.25)", up, down)
	}

	if origin, span := Elo(
		Skill{Ability: 0},
	), Elo(
		Skill{Ability: math.Ln10},
	); origin != 1500 ||
		math.Abs(span-1900) > testTolerance {
		t.Errorf("Elo = (%v, %v), want (1500, 1900)", origin, span)
	}
}

func Example() {
	data := NewDataset[string]()
	for range 3 {
		data.Add("sweden", "denmark")
	}

	data.Add("denmark", "sweden")
	skills, _ := Fit(data)
	fmt.Printf("sweden %.4f\ndenmark %.4f\n", skills["sweden"].Ability, skills["denmark"].Ability)
	// Output:
	// sweden 0.5493
	// denmark -0.5493
}
