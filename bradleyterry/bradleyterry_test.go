package bradleyterry

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/fit"
)

const testTolerance = 1e-9

func datasetOf(games [][2]string) *Dataset[string] {
	data := NewDataset[string]()
	for _, game := range games {
		if err := data.Add(game[0], game[1]); err != nil {
			panic(err)
		}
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

func matrices(games [][2]string, competitors []string) ([][]float64, []float64) {
	index := fit.Positions(competitors)

	played, won := make([][]float64, len(competitors)), make([]float64, len(competitors))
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

func fittedFour(t *testing.T) (*Dataset[string], []string, map[string]Skill) {
	t.Helper()

	data := datasetOf(fourCompetitorGames)
	competitors := data.Competitors()

	skills, err := Fit(data)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	return data, competitors, skills
}

func TestDataset(t *testing.T) {
	t.Parallel()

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
			t.Parallel()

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
	t.Parallel()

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
			t.Parallel()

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
	t.Parallel()

	names := []string{"a", "b", "c", "d"}
	data := NewDataset[string]()

	for i, first := range names {
		for _, second := range names[i+1:] {
			if err := data.Add(first, second); err != nil {
				t.Fatalf("Add(%s, %s): %v", first, second, err)
			}

			if err := data.Add(second, first); err != nil {
				t.Fatalf("Add(%s, %s): %v", second, first, err)
			}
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

func TestFit_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    *Dataset[string]
		options []Option
		want    error
	}{
		{"no games", NewDataset[string](), nil, ErrNoGames},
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
			t.Parallel()

			if _, err := Fit(tt.data, tt.options...); !errors.Is(err, tt.want) {
				t.Fatalf("Fit error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLogLikelihood(t *testing.T) {
	t.Parallel()

	data := datasetOf([][2]string{{"a", "b"}, {"a", "b"}, {"a", "b"}, {"b", "a"}})
	fitted, _ := Fit(data)

	t.Run("fitted skills maximise the likelihood", func(t *testing.T) {
		t.Parallel()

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
		t.Parallel()

		if _, err := LogLikelihood(map[string]Skill{"a": {}}, data); !errors.Is(err, ErrMissingSkill) {
			t.Errorf("error = %v, want %v", err, ErrMissingSkill)
		}
	})
}

func TestConverters(t *testing.T) {
	t.Parallel()

	strongerWinProbability, weakerWinProbability := WinProbability(
		Skill{Ability: math.Log(3)},
		Skill{Ability: 0},
	), WinProbability(
		Skill{Ability: 0},
		Skill{Ability: math.Log(3)},
	)
	if math.Abs(strongerWinProbability-0.75) > testTolerance || math.Abs(weakerWinProbability-0.25) > testTolerance {
		t.Errorf("WinProbability = (%v, %v), want (0.75, 0.25)", strongerWinProbability, weakerWinProbability)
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
		if err := data.Add("sweden", "denmark"); err != nil {
			return
		}
	}

	if err := data.Add("denmark", "sweden"); err != nil {
		return
	}

	skills, _ := Fit(data)
	fmt.Printf("sweden %.4f\ndenmark %.4f\n", skills["sweden"].Ability, skills["denmark"].Ability)
	// Output:
	// sweden 0.5493
	// denmark -0.5493
}
