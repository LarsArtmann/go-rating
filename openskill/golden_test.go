package openskill

import (
	"math"
	"reflect"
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

// rateCases holds every scenario of every model with the posterior skills that the
// pinned openskill.py reference (commit 65a675d21d9a0d5405731385e83be9aa781537ec) returned.
var rateCases = []refCase{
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
	{
		model: BradleyTerryFull, scenario: "normal", mu: 16.03354781649136, sigma: 12.429396412128556,
		sizes: []int{1, 2}, expected: []Skill{
			{Mu: 20.686574848684717, Sigma: 12.190916868103495},
			{Mu: 11.380520784298003, Sigma: 12.090638819927161},
			{Mu: 11.380520784298003, Sigma: 12.090638819927161},
		},
	},
	{
		model: BradleyTerryFull, scenario: "ranks", mu: 16.03354781649136, sigma: 12.429396412128556,
		sizes: []int{1, 2, 1, 2}, ranks: []int{2, 1, 4, 3}, expected: []Skill{
			{Mu: 22.58458782319289, Sigma: 11.44990951618401},
			{Mu: 23.594511753367236, Sigma: 11.47082891120956},
			{Mu: 23.594511753367236, Sigma: 11.47082891120956},
			{Mu: 7.329544012760081, Sigma: 11.44990951618401},
			{Mu: 10.625547676645233, Sigma: 11.47082891120956},
			{Mu: 10.625547676645233, Sigma: 11.47082891120956},
		},
	},
	{
		model: BradleyTerryFull, scenario: "ties", mu: 16.03354781649136, sigma: 12.429396412128556,
		sizes: []int{1, 2, 3}, ranks: []int{1, 2, 1}, expected: []Skill{
			{Mu: 22.368878389960223, Sigma: 12.064304058091345},
			{Mu: 9.40905558180175, Sigma: 11.91450441624131},
			{Mu: 9.40905558180175, Sigma: 11.91450441624131},
			{Mu: 16.32270947771211, Sigma: 11.999970481449761},
			{Mu: 16.32270947771211, Sigma: 11.999970481449761},
			{Mu: 16.32270947771211, Sigma: 11.999970481449761},
		},
	},
	{
		model:    BradleyTerryFull,
		scenario: "weights",
		mu:       16.03354781649136,
		sigma:    12.429396412128556,
		sizes: []int{
			3,
			2,
			3,
			2,
		},
		ranks:   []int{2, 1, 4, 3},
		weights: [][]float64{{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}},
		expected: []Skill{
			{Mu: 18.025653268906762, Sigma: 11.187853119305666},
			{Mu: 17.02960054269906, Sigma: 11.825077104049601},
			{Mu: 17.02960054269906, Sigma: 11.825077104049601},
			{Mu: 25.989955945165427, Sigma: 11.821600475923185},
			{Mu: 35.9463640738395, Sigma: 11.180502493645616},
			{Mu: 6.609803175859515, Sigma: 11.825077104049601},
			{Mu: 6.609803175859515, Sigma: 11.825077104049601},
			{Mu: 11.321675496175438, Sigma: 12.131143559677232},
			{Mu: 14.504831602241435, Sigma: 11.821600475923185},
			{Mu: 15.269189709366398, Sigma: 12.129449233716796},
		},
	},
	{
		model: BradleyTerryPartial, scenario: "normal", mu: 8.954715133403496, sigma: 5.848503823078021,
		sizes: []int{1, 2}, expected: []Skill{
			{Mu: 10.946230734590799, Sigma: 5.769748517601138},
			{Mu: 6.963199532216194, Sigma: 5.73655963735044},
			{Mu: 6.963199532216194, Sigma: 5.73655963735044},
		},
	},
	{
		model: BradleyTerryPartial, scenario: "ranks", mu: 8.954715133403496, sigma: 5.848503823078021,
		sizes: []int{1, 2, 1, 2}, ranks: []int{2, 1, 4, 3}, expected: []Skill{
			{Mu: 9.870790808603847, Sigma: 5.749148172476351},
			{Mu: 10.008429504961542, Sigma: 5.743144340247091},
			{Mu: 10.008429504961542, Sigma: 5.743144340247091},
			{Mu: 7.774882207356119, Sigma: 5.749148172476351},
			{Mu: 8.164758012692479, Sigma: 5.743144340247091},
			{Mu: 8.164758012692479, Sigma: 5.743144340247091},
		},
	},
	{
		model: BradleyTerryPartial, scenario: "ties", mu: 8.954715133403496, sigma: 5.848503823078021,
		sizes: []int{1, 2, 3}, ranks: []int{1, 2, 1}, expected: []Skill{
			{Mu: 10.338265059251315, Sigma: 5.788305447884618},
			{Mu: 7.543004512196137, Sigma: 5.7608622734328305},
			{Mu: 7.543004512196137, Sigma: 5.7608622734328305},
			{Mu: 8.982875828763039, Sigma: 5.773109870367607},
			{Mu: 8.982875828763039, Sigma: 5.773109870367607},
			{Mu: 8.982875828763039, Sigma: 5.773109870367607},
		},
	},
	{
		model:    BradleyTerryPartial,
		scenario: "weights",
		mu:       8.954715133403496,
		sigma:    5.848503823078021,
		sizes: []int{
			3,
			2,
			3,
			2,
		},
		ranks:   []int{2, 1, 4, 3},
		weights: [][]float64{{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}},
		expected: []Skill{
			{Mu: 9.210108112704093, Sigma: 5.697702786410324},
			{Mu: 9.082411623053794, Sigma: 5.773896364469605},
			{Mu: 9.082411623053794, Sigma: 5.773896364469605},
			{Mu: 10.42537627085969, Sigma: 5.7754881866116},
			{Mu: 11.896037408315884, Sigma: 5.700928536157741},
			{Mu: 7.551304590738987, Sigma: 5.773896364469605},
			{Mu: 7.551304590738987, Sigma: 5.773896364469605},
			{Mu: 8.253009862071242, Sigma: 5.8116185628720505},
			{Mu: 8.759768048961513, Sigma: 5.7754881866116},
			{Mu: 8.857241591182506, Sigma: 5.812409363022052},
		},
	},
	{
		model: ThurstoneMostellerFull, scenario: "normal", mu: 17.369819397619647, sigma: 5.379790119094205,
		sizes: []int{1, 2}, expected: []Skill{
			{Mu: 22.64925412780908, Sigma: 5.105413295791267},
			{Mu: 12.090384667430213, Sigma: 4.987055119379736},
			{Mu: 12.090384667430213, Sigma: 4.987055119379736},
		},
	},
	{
		model: ThurstoneMostellerFull, scenario: "ranks", mu: 17.369819397619647, sigma: 5.379790119094205,
		sizes: []int{1, 2, 1, 2}, ranks: []int{2, 1, 4, 3}, expected: []Skill{
			{Mu: 24.742920978542816, Sigma: 4.703892673813668},
			{Mu: 19.91742257235955, Sigma: 4.97447451720664},
			{Mu: 19.91742257235955, Sigma: 4.97447451720664},
			{Mu: 14.297181388007196, Sigma: 4.929870018015774},
			{Mu: 10.52175265156903, Sigma: 4.654743459534081},
			{Mu: 10.52175265156903, Sigma: 4.654743459534081},
		},
	},
	{
		model: ThurstoneMostellerFull, scenario: "ties", mu: 17.369819397619647, sigma: 5.379790119094205,
		sizes: []int{1, 2, 3}, ranks: []int{1, 2, 1}, expected: []Skill{
			{Mu: 29.33054632461736, Sigma: 4.8604057723269065},
			{Mu: 11.673700042291802, Sigma: 4.9104786814636086},
			{Mu: 11.673700042291802, Sigma: 4.9104786814636086},
			{Mu: 11.10521182594978, Sigma: 4.877671631939471},
			{Mu: 11.10521182594978, Sigma: 4.877671631939471},
			{Mu: 11.10521182594978, Sigma: 4.877671631939471},
		},
	},
	{
		model:    ThurstoneMostellerFull,
		scenario: "weights",
		mu:       17.369819397619647,
		sigma:    5.379790119094205,
		sizes: []int{
			3,
			2,
			3,
			2,
		},
		ranks:   []int{2, 1, 4, 3},
		weights: [][]float64{{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}},
		expected: []Skill{
			{Mu: 16.466138095448585, Sigma: 5.128721783233979},
			{Mu: 15.562456793277521, Sigma: 4.863999186851225},
			{Mu: 15.562456793277521, Sigma: 4.863999186851225},
			{Mu: 26.93049213320026, Sigma: 4.725015325817236},
			{Mu: 36.49116486878087, Sigma: 3.9626321414518726},
			{Mu: 8.095291126960399, Sigma: 4.677688246376379},
			{Mu: 8.095291126960399, Sigma: 4.677688246376379},
			{Mu: 12.732555262290024, Sigma: 5.041321924864341},
			{Mu: 18.89103753704041, Sigma: 4.8761944947985265},
			{Mu: 20.41225567646117, Sigma: 4.313404610311769},
		},
	},
	{
		model: ThurstoneMostellerPartial, scenario: "normal", mu: 26.469640334617008, sigma: 7.974532802151592,
		sizes: []int{1, 2}, expected: []Skill{
			{Mu: 29.50521154123705, Sigma: 7.916012842128793},
			{Mu: 23.434069127996967, Sigma: 7.891463730090605},
			{Mu: 23.434069127996967, Sigma: 7.891463730090605},
		},
	},
	{
		model: ThurstoneMostellerPartial, scenario: "ranks", mu: 26.469640334617008, sigma: 7.974532802151592,
		sizes: []int{1, 2, 1, 2}, ranks: []int{2, 1, 4, 3}, expected: []Skill{
			{Mu: 27.91178106308775, Sigma: 7.9190101914124975},
			{Mu: 27.441111340399758, Sigma: 7.930801109129218},
			{Mu: 27.441111340399758, Sigma: 7.930801109129218},
			{Mu: 25.33000132176046, Sigma: 7.928540160592034},
			{Mu: 25.195667613220067, Sigma: 7.9173241864045165},
			{Mu: 25.195667613220067, Sigma: 7.9173241864045165},
		},
	},
	{
		model: ThurstoneMostellerPartial, scenario: "ties", mu: 26.469640334617008, sigma: 7.974532802151592,
		sizes: []int{1, 2, 3}, ranks: []int{1, 2, 1}, expected: []Skill{
			{Mu: 29.443094612209862, Sigma: 7.919695615857686},
			{Mu: 24.603904695758974, Sigma: 7.9209068622595575},
			{Mu: 24.603904695758974, Sigma: 7.9209068622595575},
			{Mu: 25.36192169588219, Sigma: 7.915089546856875},
			{Mu: 25.36192169588219, Sigma: 7.915089546856875},
			{Mu: 25.36192169588219, Sigma: 7.915089546856875},
		},
	},
	{
		model:    ThurstoneMostellerPartial,
		scenario: "weights",
		mu:       26.469640334617008,
		sigma:    7.974532802151592,
		sizes: []int{
			3,
			2,
			3,
			2,
		},
		ranks:   []int{2, 1, 4, 3},
		weights: [][]float64{{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}},
		expected: []Skill{
			{Mu: 26.427517800681336, Sigma: 7.956025338955594},
			{Mu: 26.385395266745665, Sigma: 7.937037264065903},
			{Mu: 26.385395266745665, Sigma: 7.937037264065903},
			{Mu: 28.431266290509193, Sigma: 7.931947363860401},
			{Mu: 30.392892246401377, Sigma: 7.888691913686816},
			{Mu: 24.59126431443039, Sigma: 7.930267851061856},
			{Mu: 24.59126431443039, Sigma: 7.930267851061856},
			{Mu: 25.530452324523697, Sigma: 7.952649434201831},
			{Mu: 26.470635466782788, Sigma: 7.937473829418651},
			{Mu: 26.471630598948565, Sigma: 7.8998014993021055},
		},
	},
}

// TestRateTeams_Reference rates every scenario of every model against the pinned
// reference values and checks that the input skills are left untouched.
func TestRateTeams_Reference(t *testing.T) {
	for _, tc := range rateCases {
		t.Run(tc.model.String()+"/"+tc.scenario, func(t *testing.T) {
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
	system, err := New(PlackettLuce, Mu(predictMu), Sigma(predictSigma))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	for _, tc := range predictCases {
		t.Run(tc.name, func(t *testing.T) {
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
