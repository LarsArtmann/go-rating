package openskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkRateTeams_FourSides measures Default, the Plackett-Luce model with the full pair approximation, rating a match of four single-member sides of newcomers with ranks in a non-input order.
func BenchmarkRateTeams_FourSides(b *testing.B) {
	system := Default()
	teams := [][]Skill{
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
	}
	match := rating.Match{Ranks: []int{2, 0, 3, 1}}

	var rated [][]Skill

	b.ReportAllocs()

	for b.Loop() {
		result, err := system.RateTeams(teams, match)
		if err != nil {
			b.Fatalf("RateTeams: %v", err)
		}

		rated = result
	}

	if len(rated) != len(teams) || len(rated[0]) != 1 {
		b.Fatalf("RateTeams: got %d teams, want %d of one member", len(rated), len(teams))
	}
}

// BenchmarkRateTeams_Partial measures the Thurstone-Mosteller model with the partial pair approximation rating a match of six single-member sides of newcomers with ranks in a non-input order: the pairing window of four covers every other side up to five sides, so six is the smallest match the window cuts.
func BenchmarkRateTeams_Partial(b *testing.B) {
	system, err := New(ThurstoneMostellerPartial)
	if err != nil {
		b.Fatalf("New: %v", err)
	}

	teams := [][]Skill{
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
	}
	match := rating.Match{Ranks: []int{3, 0, 5, 1, 4, 2}}

	var rated [][]Skill

	b.ReportAllocs()

	for b.Loop() {
		result, err := system.RateTeams(teams, match)
		if err != nil {
			b.Fatalf("RateTeams: %v", err)
		}

		rated = result
	}

	if len(rated) != len(teams) || len(rated[0]) != 1 {
		b.Fatalf("RateTeams: got %d teams, want %d of one member", len(rated), len(teams))
	}
}

// BenchmarkPredictWin measures Default, the Plackett-Luce model with the full pair approximation, predicting the win probabilities of the same four single-member sides of newcomers.
func BenchmarkPredictWin(b *testing.B) {
	system := Default()
	teams := [][]Skill{
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
	}

	var wins []float64

	b.ReportAllocs()

	for b.Loop() {
		result, err := system.PredictWin(teams)
		if err != nil {
			b.Fatalf("PredictWin: %v", err)
		}

		wins = result
	}

	if len(wins) != len(teams) {
		b.Fatalf("PredictWin: got %d probabilities, want %d", len(wins), len(teams))
	}
}

// BenchmarkRateTeams_EveryModel measures each of the five Weng-Lin models rating a match of four single-member sides with the newcomer skill, one sub-benchmark per model.
func BenchmarkRateTeams_EveryModel(b *testing.B) {
	for _, model := range []Model{PlackettLuce, BradleyTerryFull, BradleyTerryPartial, ThurstoneMostellerFull, ThurstoneMostellerPartial} {
		b.Run(model.String(), func(b *testing.B) { rateTeamsOfModel(b, model) })
	}
}

// rateTeamsOfModel times RateTeams of one model on the four-side match of BenchmarkRateTeams_FourSides.
func rateTeamsOfModel(b *testing.B, model Model) {
	b.Helper()
	b.ReportAllocs()

	system, err := New(model)
	if err != nil {
		b.Fatalf("New(%s): %v", model, err)
	}

	teams := [][]Skill{
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
		{system.Newcomer()},
	}
	match := rating.Match{Ranks: []int{2, 0, 3, 1}}

	var rated [][]Skill

	for b.Loop() {
		result, err := system.RateTeams(teams, match)
		if err != nil {
			b.Fatalf("RateTeams: %v", err)
		}

		rated = result
	}

	if len(rated) != len(teams) || len(rated[0]) != 1 {
		b.Fatalf("RateTeams: got %d teams, want %d of one member", len(rated), len(teams))
	}
}
