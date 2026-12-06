// This file holds the reference vectors of TrueSkill for matches of single competitors: one against one, one against many and free-for-all ratings.

package trueskill

import "testing"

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
