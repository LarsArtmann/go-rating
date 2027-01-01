// This file holds the benchmarks of the public entry points: rating a match
// of teams, the win probability of two competitors, the quality of a pairing
// of teams and the first-place prediction of a free-for-all.

package trueskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkRateTeams_TwoTeamsOfTwo measures how long a decided match of two
// teams of two newcomers takes to rate with Microsoft's settings.
func BenchmarkRateTeams_TwoTeamsOfTwo(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	teams := [][]Skill{
		{system.Newcomer(), system.Newcomer()},
		{system.Newcomer(), system.Newcomer()},
	}
	match := rating.Match{Ranks: []int{0, 1}}

	var last [][]Skill

	for b.Loop() {
		rated, err := system.RateTeams(teams, match)
		if err != nil {
			b.Fatalf("RateTeams returned an error: %v", err)
		}

		last = rated
	}

	if len(last) != len(teams) || len(last[0]) != len(teams[0]) {
		b.Fatalf("RateTeams returned the wrong shape: %v", last)
	}
}

// BenchmarkWinProbability measures how long computing the win probability of
// two newcomers takes with Microsoft's settings.
func BenchmarkWinProbability(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	first := system.Newcomer()
	second := system.Newcomer()

	var last float64

	for b.Loop() {
		last = system.WinProbability(first, second)
	}

	if last <= 0 || last >= 1 {
		b.Fatalf("WinProbability = %v, want a probability strictly between 0 and 1", last)
	}
}

// BenchmarkQuality measures how long computing the quality of a match between
// two teams of two newcomers takes with Microsoft's settings.
func BenchmarkQuality(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	teams := [][]Skill{
		{system.Newcomer(), system.Newcomer()},
		{system.Newcomer(), system.Newcomer()},
	}

	var last float64

	for b.Loop() {
		last = system.Quality(teams)
	}

	if last <= 0 || last > 1 {
		b.Fatalf("Quality = %v, want a value from 0 to 1", last)
	}
}

// BenchmarkPredictWin measures how long the first-place prediction of a
// free-for-all of eight newcomers takes with Microsoft's settings: 128
// quadrature points times 8 teams of distribution-function evaluations.
func BenchmarkPredictWin(b *testing.B) {
	b.ReportAllocs()

	system := Default()
	teams := freeForAll(8)

	var last []float64

	for b.Loop() {
		predicted, err := system.PredictWin(teams)
		if err != nil {
			b.Fatalf("PredictWin returned an error: %v", err)
		}

		last = predicted
	}

	if len(last) != len(teams) {
		b.Fatalf("PredictWin returned the wrong shape: %v", last)
	}
}
