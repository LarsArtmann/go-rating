// This file benchmarks recording games into a Dataset and fitting it.

package whr

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchSetupGames is the number of games a benchmark dataset is built with before the timed loop.
	benchSetupGames = 1000
	// benchDays is the number of days the games of a benchmark dataset spread over.
	benchDays = 30
)

// recordBenchGames returns a fresh dataset with benchSetupGames games recorded
// into it, between benchCompetitors competitors over benchDays days, built
// from the index i with the deterministic pattern winner i % 20, loser
// (i*7+3) % 20 when the two differ, day i / 34.
func recordBenchGames(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()

	for i := range benchSetupGames {
		winner := i % benchCompetitors
		loser := (i*7 + 3) % benchCompetitors
		day := i / 34

		if winner == loser {
			continue
		}

		if err := data.AddGame(day, winner, loser); err != nil {
			tb.Fatalf("AddGame(%d, %d, %d) = %v, want nil", day, winner, loser, err)
		}
	}

	return data
}

// BenchmarkAddGame measures a fresh dataset plus a thousand recorded games:
// every iteration builds a new dataset with benchSetupGames games recorded
// into it through AddGame, so the reported time and allocations are per
// thousand games, not per game. Every iteration builds a fresh dataset,
// because AddGame appends and a shared dataset would grow by more than a
// million games at the default benchtime.
func BenchmarkAddGame(b *testing.B) {
	b.ReportAllocs()

	last := 0

	for b.Loop() {
		data := recordBenchGames(b)

		last = len(data.games)
	}

	if last != benchSetupGames {
		b.Fatalf("game count after the run is %d, want %d", last, benchSetupGames)
	}
}

// BenchmarkFit_TenIterations measures Fit over a dataset of benchSetupGames
// games between benchCompetitors competitors spread over benchDays days, with
// whr.Iterations(10) so the run stays short.
func BenchmarkFit_TenIterations(b *testing.B) {
	b.ReportAllocs()

	data := recordBenchGames(b)

	var fitted *Ratings[int]

	for b.Loop() {
		result, err := Fit(data, Iterations(10))
		if err != nil {
			fitted = nil

			break
		}

		fitted = result
	}

	if fitted == nil {
		b.Fatal("Fit returned an error")
	}
}
