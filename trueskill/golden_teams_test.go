// This file holds the reference vectors of TrueSkill for matches of teams: several teams, upsets, certain skills, the example of the Microsoft paper and partial play.

package trueskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

func TestRateTeams_Reference_MultipleTeams(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rated, err := goldenSystem.RateTeams(newcomerTeams(1, 2), rating.Match{Weights: testCase.weights})
			if err != nil {
				t.Fatalf("RateTeams returned an error: %v", err)
			}

			assertSkills(t, flattenSkills(rated), testCase.want)
		})
	}
}
