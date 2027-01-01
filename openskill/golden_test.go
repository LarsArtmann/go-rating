package openskill

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// The tolerances: rating updates at rateTolerance, predictions at predictTolerance.
const (
	rateTolerance    = 1e-9
	predictTolerance = 1e-12
)

// refCase is one scenario of one model, with the values the pinned reference run produced.
type refCase struct {
	model    Model
	scenario string
	mu       float64
	sigma    float64
	sizes    []int
	ranks    []int
	weights  [][]float64
	expected []Skill // the posterior skills, flattened team by team in input order
}

// plackettLuceRateCases holds every PlackettLuce scenario with the posterior skills that the
// pinned openskill.py reference (commit 65a675d21d9a0d5405731385e83be9aa781537ec) returned.
var plackettLuceRateCases = []refCase{
	{
		model: PlackettLuce, scenario: "normal", mu: 20.35125162611535, sigma: 8.33148112355601,
		sizes: []int{1, 2}, expected: []Skill{
			{Mu: 23.855123082692877, Sigma: 8.22447878583752},
			{Mu: 16.84738016953782, Sigma: 8.179571171464575},
			{Mu: 16.84738016953782, Sigma: 8.179571171464575},
		},
	},
	{
		model: PlackettLuce, scenario: "ranks", mu: 20.35125162611535, sigma: 8.33148112355601,
		sizes: []int{1, 2, 1, 2}, ranks: []int{2, 1, 4, 3}, expected: []Skill{
			{Mu: 22.35555943890167, Sigma: 8.265434830225024},
			{Mu: 22.373451456616035, Sigma: 8.258479912445537},
			{Mu: 22.373451456616035, Sigma: 8.258479912445537},
			{Mu: 18.311159777900297, Sigma: 8.219170401234347},
			{Mu: 18.364835831043397, Sigma: 8.112716571808326},
			{Mu: 18.364835831043397, Sigma: 8.112716571808326},
		},
	},
	{
		model: PlackettLuce, scenario: "ties", mu: 20.35125162611535, sigma: 8.33148112355601,
		sizes: []int{1, 2, 3}, ranks: []int{1, 2, 1}, expected: []Skill{
			{Mu: 21.63766806988004, Sigma: 8.310709773172306},
			{Mu: 19.53956360838512, Sigma: 8.268148437657915},
			{Mu: 19.53956360838512, Sigma: 8.268148437657915},
			{Mu: 19.87652320008089, Sigma: 8.237522411103104},
			{Mu: 19.87652320008089, Sigma: 8.237522411103104},
			{Mu: 19.87652320008089, Sigma: 8.237522411103104},
		},
	},
	{
		model:    PlackettLuce,
		scenario: "weights",
		mu:       20.35125162611535,
		sigma:    8.33148112355601,
		sizes: []int{
			3,
			2,
			3,
			2,
		},
		ranks:   []int{2, 1, 4, 3},
		weights: [][]float64{{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}},
		expected: []Skill{
			{Mu: 21.649872897994697, Sigma: 8.146110527078056},
			{Mu: 21.000562262055023, Sigma: 8.239527864992827},
			{Mu: 21.000562262055023, Sigma: 8.239527864992827},
			{Mu: 22.456685723244924, Sigma: 8.309959046469814},
			{Mu: 24.562119820374498, Sigma: 8.28796214707792},
			{Mu: 16.789694067795875, Sigma: 8.195623892204544},
			{Mu: 16.789694067795875, Sigma: 8.195623892204544},
			{Mu: 18.570472846955614, Sigma: 8.264041781691587},
			{Mu: 21.158064451365576, Sigma: 8.249053790497177},
			{Mu: 21.964877276615802, Sigma: 8.165369233562995},
		},
	},
}

// TestRateTeams_Reference rates every scenario of every model against the pinned
// reference values and checks that the input skills are left untouched.
func TestRateTeams_Reference(t *testing.T) {
	t.Parallel()

	for _, tc := range slices.Concat(plackettLuceRateCases, pairwiseRateCases) {
		t.Run(tc.model.String()+"/"+tc.scenario, func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model, Mu(tc.mu), Sigma(tc.sigma))
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			teams, snapshot := newcomers(tc.mu, tc.sigma, tc.sizes), newcomers(tc.mu, tc.sigma, tc.sizes)

			got, err := system.RateTeams(teams, rating.Match{Ranks: tc.ranks, Weights: tc.weights})
			if err != nil {
				t.Fatalf("RateTeams: %v", err)
			}

			if !reflect.DeepEqual(teams, snapshot) {
				t.Error("RateTeams modified its input skills")
			}

			within(t, flatten(got), tc.expected, rateTolerance)
		})
	}
}

// predictMu and predictSigma are the PlackettLuce system values the predict entries used.
const (
	predictMu    = 20.35125162611535
	predictSigma = 8.33148112355601
)

// predictCases holds the predict_* entries of the PlackettLuce model for newcomers.
var predictCases = []struct {
	name  string
	teams int
	win   []float64
	draw  float64
}{
	{name: "two", teams: 2, win: []float64{0.5, 0.5}, draw: 0.23711513777204413},
	{name: "four", teams: 4, win: []float64{0.25, 0.25, 0.25, 0.25}, draw: 0.15974011602825094},
}

// TestPredict_Reference checks PlackettLuce's win and draw predictions for two and
// four one-member teams of newcomers against the pinned reference values.
func TestPredict_Reference(t *testing.T) {
	t.Parallel()

	system, err := New(PlackettLuce, Mu(predictMu), Sigma(predictSigma))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	for _, tc := range predictCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sizes := make([]int, tc.teams)
			for i := range sizes {
				sizes[i] = 1
			}

			wins, err := system.PredictWin(newcomers(predictMu, predictSigma, sizes))
			if err != nil {
				t.Fatalf("PredictWin: %v", err)
			}

			withinFloats(t, wins, tc.win, predictTolerance)

			draw, err := system.PredictDraw(newcomers(predictMu, predictSigma, sizes))
			if err != nil {
				t.Fatalf("PredictDraw: %v", err)
			}

			withinFloats(t, []float64{draw}, []float64{tc.draw}, predictTolerance)
		})
	}
}

// newcomers builds teams of the given sizes whose members are all newcomers at mu and sigma.
func newcomers(mu, sigma float64, sizes []int) [][]Skill {
	teams := make([][]Skill, len(sizes))
	for i, size := range sizes {
		team := make([]Skill, size)
		for j := range team {
			team[j] = Skill{Mu: mu, Sigma: sigma}
		}

		teams[i] = team
	}

	return teams
}

// flatten concatenates teams into one slice in input order.
func flatten(teams [][]Skill) []Skill {
	var skills []Skill
	for _, team := range teams {
		skills = append(skills, team...)
	}

	return skills
}

// within fails the test when any got skill deviates from want by more than tolerance.
//
//nolint:unparam // the tolerance parameter mirrors withinFloats, so both helpers are called the same way.
func within(t *testing.T, got, want []Skill, tolerance float64) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d skills, want %d", len(got), len(want))
	}

	for i, w := range want {
		if math.Abs(got[i].Mu-w.Mu) > tolerance || math.Abs(got[i].Sigma-w.Sigma) > tolerance {
			t.Errorf("skill %d: got (%v, %v), want (%v, %v)", i, got[i].Mu, got[i].Sigma, w.Mu, w.Sigma)
		}
	}
}

// withinFloats fails the test when any got value deviates from want by more than tolerance.
//
//nolint:unparam // the tolerance parameter mirrors within, so both helpers are called the same way.
func withinFloats(t *testing.T, got, want []float64, tolerance float64) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d values, want %d", len(got), len(want))
	}

	for i, w := range want {
		if math.Abs(got[i]-w) > tolerance {
			t.Errorf("value %d: got %v, want %v", i, got[i], w)
		}
	}
}
