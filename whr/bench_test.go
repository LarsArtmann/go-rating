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

// buildBenchDataset returns a dataset of benchSetupGames games between
// benchCompetitors competitors over benchDays days, built from the index i
// with the deterministic pattern winner i % 20, loser (i*7+3) % 20 when the
// two differ, day i / 34.
func buildBenchDataset(tb testing.TB) *Dataset[int] {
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

// BenchmarkAddGame measures one AddGame call: appending a single decided game
// to a dataset that already holds benchSetupGames games. Every iteration
// builds a fresh dataset outside the timer, because AddGame appends and a
// shared dataset would grow by more than a million games at the default
// benchtime.
func BenchmarkAddGame(b *testing.B) {
	b.ReportAllocs()

	last := 0

	for b.Loop() {
		b.StopTimer()
		data := buildBenchDataset(b)
		b.StartTimer()

		if err := data.AddGame(benchDays, benchCompetitors, benchCompetitors+1); err != nil {
			last = -1

			break
		}

		last = len(data.games)
	}

	if last <= benchSetupGames {
		b.Fatalf("game count after the run is %d, want more than %d", last, benchSetupGames)
	}
}

// BenchmarkFit_TenIterations measures Fit over a dataset of benchSetupGames
// games between benchCompetitors competitors spread over benchDays days, with
// whr.Iterations(10) so the run stays short.
func BenchmarkFit_TenIterations(b *testing.B) {
	b.ReportAllocs()

	data := buildBenchDataset(b)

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
