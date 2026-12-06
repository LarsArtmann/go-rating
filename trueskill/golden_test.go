package trueskill

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// goldenTolerance is the precision the reference implementation rounds its
// published test values to.
const goldenTolerance = 1e-3

// goldenCase is one published case of github.com/sublee/trueskill: a match of
// teams and, flattened in team and member order, the expected posteriors.
type goldenCase struct {
	name  string
	teams [][]Skill
	ranks []int
	want  []Skill
}

// goldenSystem is the default system; Default is a value, so it is shared.
var goldenSystem = Default()

// newcomerTeams returns teams of newcomers of the given sizes.
func newcomerTeams(sizes ...int) [][]Skill {
	teams := make([][]Skill, len(sizes))
	for i, size := range sizes {
		for range size {
			teams[i] = append(teams[i], goldenSystem.Newcomer())
		}
	}

	return teams
}

// skillTeams builds teams of the given sizes from skills carrying a mean and a
// deviation, the way the reference's Rating(mu, sigma) does.
func skillTeams(sizes []int, pairs ...Skill) [][]Skill {
	teams := make([][]Skill, len(sizes))
	k := 0

	for i, size := range sizes {
		for range size {
			teams[i] = append(teams[i], Skill{Mu: pairs[k].Mu, Sigma: pairs[k].Sigma})
			k++
		}
	}

	return teams
}

// run rates the case through the public API and compares the posteriors with
// the expected values within goldenTolerance.
func (c goldenCase) run(t *testing.T) {
	t.Helper()

	rated, err := goldenSystem.RateTeams(c.teams, rating.Match{Ranks: c.ranks})
	if err != nil {
		t.Fatalf("RateTeams returned an error: %v", err)
	}

	assertSkills(t, flattenSkills(rated), c.want)
}

// runGolden runs every case as a subtest named after it.
func runGolden(t *testing.T, cases []goldenCase) {
	t.Helper()

	for _, c := range cases {
		t.Run(c.name, c.run)
	}
}

// singles returns newcomer teams of one member each.
func singles(n int) [][]Skill {
	sizes := make([]int, n)
	for i := range sizes {
		sizes[i] = 1
	}

	return newcomerTeams(sizes...)
}

// ones returns n ranks of zero, a tie of everyone; nil ranks mean the input order.
func ones(n int) []int {
	ranks := make([]int, n)
	for i := range ranks {
		ranks[i] = 0
	}

	return ranks
}

func TestRate_Reference_NvsN(t *testing.T) {
	runGolden(t, []goldenCase{
		{"1 vs 1", newcomerTeams(1, 1), nil, []Skill{{29.396, 7.171}, {20.604, 7.171}}},
		{"1 vs 1 drawn", newcomerTeams(1, 1), ones(2), []Skill{{25, 6.458}, {25, 6.458}}},
		{
			"2 vs 2",
			newcomerTeams(2, 2),
			nil,
			[]Skill{{28.108, 7.774}, {28.108, 7.774}, {21.892, 7.774}, {21.892, 7.774}},
		},
		{"2 vs 2 drawn", newcomerTeams(2, 2), ones(2), []Skill{{25, 7.455}, {25, 7.455}, {25, 7.455}, {25, 7.455}}},
		{"4 vs 4", newcomerTeams(4, 4), nil, []Skill{
			{27.198, 8.059},
			{27.198, 8.059},
			{27.198, 8.059},
			{27.198, 8.059},
			{22.802, 8.059},
			{22.802, 8.059},
			{22.802, 8.059},
			{22.802, 8.059},
		}},
	})
}

func TestRate_Reference_OneVsN(t *testing.T) {
	runGolden(t, []goldenCase{
		{"1 vs 2", newcomerTeams(1, 2), nil, []Skill{{33.730, 7.317}, {16.270, 7.317}, {16.270, 7.317}}},
		{"1 vs 2 drawn", newcomerTeams(1, 2), ones(2), []Skill{{31.660, 7.138}, {18.340, 7.138}, {18.340, 7.138}}},
		{
			"1 vs 3",
			newcomerTeams(1, 3),
			nil,
			[]Skill{{36.337, 7.527}, {13.663, 7.527}, {13.663, 7.527}, {13.663, 7.527}},
		},
		{"1 vs 3 drawn", newcomerTeams(1, 3), ones(2), []Skill{
			{34.990, 7.455}, {15.010, 7.455}, {15.010, 7.455}, {15.010, 7.455},
		}},
		{"1 vs 7", newcomerTeams(1, 7), nil, []Skill{
			{40.582, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
			{9.418, 7.917},
		}},
	})
}

func TestRate_Reference_FreeForAllSmall(t *testing.T) {
	runGolden(t, []goldenCase{
		{"3 players", singles(3), nil, []Skill{{31.675, 6.656}, {25, 6.208}, {18.325, 6.656}}},
		{"3 players drawn", singles(3), ones(3), []Skill{{25, 5.698}, {25, 5.695}, {25, 5.698}}},
		{"4 players", singles(4), nil, []Skill{
			{33.207, 6.348}, {27.401, 5.787}, {22.599, 5.787}, {16.793, 6.348},
		}},
		{"5 players", singles(5), nil, []Skill{
			{34.363, 6.136}, {29.058, 5.536}, {25, 5.420}, {20.942, 5.536}, {15.637, 6.136},
		}},
		{"8 players drawn", singles(8), ones(8), []Skill{
			{25, 4.592},
			{25, 4.583},
			{25, 4.576},
			{25, 4.573},
			{25, 4.573},
			{25, 4.576},
			{25, 4.583},
			{25, 4.592},
		}},
	})
}

func TestRate_Reference_FreeForAll16(t *testing.T) {
	runGolden(t, []goldenCase{{"16 players", singles(16), nil, []Skill{
		{40.539, 5.276},
		{36.810, 4.711},
		{34.347, 4.524},
		{32.336, 4.433},
		{30.550, 4.380},
		{28.893, 4.349},
		{27.310, 4.330},
		{25.766, 4.322},
		{24.234, 4.322},
		{22.690, 4.330},
		{21.107, 4.349},
		{19.450, 4.380},
		{17.664, 4.433},
		{15.653, 4.524},
		{13.190, 4.711},
		{9.461, 5.276},
	}}})
}

// singlesCase is a free-for-all of newcomers rated through Rate.
type singlesCase struct {
	name    string
	players int
	ranks   []int
	want    []Skill
}

// TestRate_Singles checks that Rate rates a free-for-all of newcomers like the
// reference, on the same values as the RateTeams cases.
func TestRate_Singles(t *testing.T) {
	cases := []singlesCase{
		{"3 players", 3, nil, []Skill{{31.675, 6.656}, {25, 6.208}, {18.325, 6.656}}},
		{"3 players drawn", 3, ones(3), []Skill{{25, 5.698}, {25, 5.695}, {25, 5.698}}},
		{"4 players", 4, nil, []Skill{
			{33.207, 6.348}, {27.401, 5.787}, {22.599, 5.787}, {16.793, 6.348},
		}},
		{"5 players", 5, nil, []Skill{
			{34.363, 6.136}, {29.058, 5.536}, {25, 5.420}, {20.942, 5.536}, {15.637, 6.136},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			skills := make([]Skill, c.players)
			for i := range skills {
				skills[i] = goldenSystem.Newcomer()
			}

			got, err := goldenSystem.Rate(skills, rating.Match{Ranks: c.ranks})
			if err != nil {
				t.Fatalf("Rate returned an error: %v", err)
			}

			assertSkills(t, got, c.want)
		})
	}
}

func TestRateTeams_Reference_MultipleTeams(t *testing.T) {
	runGolden(t, []goldenCase{
		{
			"2 vs 4 vs 2, ranks 0 1 1",
			skillTeams(
				[]int{2, 4, 2},
				Skill{
					40,
					4,
				},
				Skill{45, 3},
				Skill{20, 7},
				Skill{19, 6},
				Skill{30, 9},
				Skill{10, 4},
				Skill{50, 5},
				Skill{30, 2},
			),
			[]int{0, 1, 1},
			[]Skill{
				{40.877, 3.840},
				{45.493, 2.934},
				{19.609, 6.396},
				{18.712, 5.625},
				{29.353, 7.673},
				{9.872, 3.891},
				{48.830, 4.590},
				{29.813, 1.976},
			},
		},
		{
			"unsorted groups, ranks 2 1 0", newcomerTeams(1, 1, 1),
			[]int{2, 1, 0},
			[]Skill{{18.325, 6.656}, {25, 6.208}, {31.675, 6.656}},
		},
	})
}

func TestRateTeams_Reference_Upset(t *testing.T) {
	runGolden(t, []goldenCase{
		{
			"1 vs 1 drawn, underdog", skillTeams([]int{1, 1}, Skill{25, 25.0 / 3}, Skill{50, 12.5}), ones(2),
			[]Skill{{31.662, 7.137}, {35.010, 7.910}},
		},
		{
			"2 vs 2", skillTeams([]int{2, 2}, Skill{20, 8}, Skill{25, 6}, Skill{35, 7}, Skill{40, 5}), nil,
			[]Skill{{29.698, 7.008}, {30.455, 5.594}, {27.575, 6.346}, {36.211, 4.768}},
		},
		{
			"3 vs 2, ranks 0 1",
			skillTeams([]int{3, 2}, Skill{28, 7}, Skill{27, 6}, Skill{26, 5}, Skill{30, 4}, Skill{31, 3}),
			[]int{0, 1},
			[]Skill{{28.658, 6.770}, {27.484, 5.856}, {26.336, 4.917}, {29.785, 3.958}, {30.879, 2.983}},
		},
		{
			"3 vs 2, ranks 1 0",
			skillTeams([]int{3, 2}, Skill{28, 7}, Skill{27, 6}, Skill{26, 5}, Skill{30, 4}, Skill{31, 3}),
			[]int{1, 0},
			[]Skill{{21.840, 6.314}, {22.474, 5.575}, {22.857, 4.757}, {32.012, 3.877}, {32.132, 2.949}},
		},
	})
}

func TestRateTeams_Reference_CertainSkills(t *testing.T) {
	runGolden(t, []goldenCase{
		{
			"8 players with certain skills",
			skillTeams(
				[]int{1, 1, 1, 1, 1, 1, 1, 1},
				Skill{
					10,
					8,
				},
				Skill{15, 7},
				Skill{20, 6},
				Skill{25, 5},
				Skill{30, 4},
				Skill{35, 3},
				Skill{40, 2},
				Skill{45, 1},
			),
			nil,
			[]Skill{
				{35.135, 4.506},
				{32.585, 4.037},
				{31.329, 3.756},
				{30.984, 3.453},
				{31.751, 3.064},
				{34.051, 2.541},
				{38.263, 1.849},
				{44.118, 0.983},
			},
		},
	})
}

func TestRateTeams_MicrosoftExample(t *testing.T) {
	rated, err := goldenSystem.RateTeams(singles(8), rating.Match{})
	if err != nil {
		t.Fatalf("RateTeams returned an error: %v", err)
	}

	want := []Skill{
		{36.771, 5.749},
		{32.242, 5.133},
		{29.074, 4.943},
		{26.322, 4.874},
		{23.678, 4.874},
		{20.926, 4.943},
		{17.758, 5.133},
		{13.229, 5.749},
	}
	assertSkills(t, flattenSkills(rated), want)
}

func TestRateTeams_PartialPlay(t *testing.T) {
	cases := []struct {
		name    string
		weights [][]float64
		want    []Skill
	}{
		{"weights 1 / 1 1", [][]float64{{1}, {1, 1}}, []Skill{{33.730, 7.317}, {16.270, 7.317}, {16.270, 7.317}}},
		{
			"weights .5 / .5 .5",
			[][]float64{{0.5}, {0.5, 0.5}},
			[]Skill{{33.939, 7.312}, {16.061, 7.312}, {16.061, 7.312}},
		},
		{"weights 1 / 0 1", [][]float64{{1}, {0, 1}}, []Skill{{29.440, 7.166}, {25, 8.333}, {20.560, 7.166}}},
		{"weights 1 / .5 1", [][]float64{{1}, {0.5, 1}}, []Skill{{32.417, 7.056}, {21.291, 8.033}, {17.583, 7.056}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rated, err := goldenSystem.RateTeams(newcomerTeams(1, 2), rating.Match{Weights: c.weights})
			if err != nil {
				t.Fatalf("RateTeams returned an error: %v", err)
			}

			assertSkills(t, flattenSkills(rated), c.want)
		})
	}
}

func TestDrawProbability(t *testing.T) {
	ts, err := New(DrawProbability(0.5))
	if err != nil {
		t.Fatalf("New returned an error: %v", err)
	}

	want := []Skill{{30.267, 7.077}, {19.733, 7.077}}

	got, err := ts.Rate([]Skill{ts.Newcomer(), ts.Newcomer()}, rating.Match{})
	if err != nil {
		t.Fatalf("Rate returned an error: %v", err)
	}

	assertSkills(t, got, want)
}

func TestExtremeUpset(t *testing.T) {
	cases := []struct {
		name string
		sk   [4]float64
	}{
		{"newcomer against mean 1000", [4]float64{25, 25.0 / 3, 1000, 25.0 / 3}},
		{"issue 5", [4]float64{-323.263, 2.965, -48.441, 2.190}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := goldenSystem.Rate([]Skill{{c.sk[0], c.sk[1]}, {c.sk[2], c.sk[3]}}, rating.Match{})
			if !errors.Is(err, ErrFloatingPoint) {
				t.Fatalf("want an error wrapping ErrFloatingPoint, got %v and %s", err, fmt.Sprint(got))
			}
		})
	}
}

// flattenSkills appends the members of every team in order.
func flattenSkills(teams [][]Skill) []Skill {
	var all []Skill
	for _, team := range teams {
		all = append(all, team...)
	}

	return all
}

// assertSkills fails the test for every skill that leaves goldenTolerance.
func assertSkills(t *testing.T, got, want []Skill) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d skills, want %d", len(got), len(want))
	}

	for i := range want {
		dMu, dSigma := got[i].Mu-want[i].Mu, got[i].Sigma-want[i].Sigma
		if math.Abs(dMu) > goldenTolerance || math.Abs(dSigma) > goldenTolerance {
			t.Errorf("skill %d: got %.3f ± %.3f, want %.3f ± %.3f (deviation %.6f, %.6f)",
				i, got[i].Mu, got[i].Sigma, want[i].Mu, want[i].Sigma, dMu, dSigma)
		}
	}
}
