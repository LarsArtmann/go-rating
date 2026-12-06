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

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.run(t)
		})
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
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skills := make([]Skill, testCase.players)
			for i := range skills {
				skills[i] = goldenSystem.Newcomer()
			}

			got, err := goldenSystem.Rate(skills, rating.Match{Ranks: testCase.ranks})
			if err != nil {
				t.Fatalf("Rate returned an error: %v", err)
			}

			assertSkills(t, got, testCase.want)
		})
	}
}

func TestDrawProbability(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

	cases := []struct {
		name string
		sk   [4]float64
	}{
		{"newcomer against mean 1000", [4]float64{25, 25.0 / 3, 1000, 25.0 / 3}},
		{"issue 5", [4]float64{-323.263, 2.965, -48.441, 2.190}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			pair := []Skill{{testCase.sk[0], testCase.sk[1]}, {testCase.sk[2], testCase.sk[3]}}

			got, err := goldenSystem.Rate(pair, rating.Match{})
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
