// This file benchmarks a fit over a dataset of recorded comparisons and ties.

package davidson

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchComparisons is the number of comparisons and ties a benchmark dataset is built with before the timed loop.
	benchComparisons = 400
	// benchTieEvery is the distance between two ties: every comparison whose index is a multiple of it is recorded as a tie.
	benchTieEvery = 5
)

// recordBenchComparisons returns a fresh dataset with about benchComparisons
// comparisons recorded into it, between benchCompetitors competitors, built
// from the index i with the deterministic pattern winner i % 20, loser
// (i*7+3) % 20 when the two differ, so that every competitor wins and loses;
// every benchTieEvery-th of them is a tie between the same two competitors.
func recordBenchComparisons(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()

	for i := range benchComparisons {
		winner := i % benchCompetitors
		loser := (i*7 + 3) % benchCompetitors

		if winner == loser {
			continue
		}

		var err error

		if i%benchTieEvery == 0 {
			err = data.AddTie(winner, loser)
		} else {
			err = data.Add(winner, loser)
		}

		if err != nil {
			tb.Fatalf("recording %d against %d = %v, want nil", winner, loser, err)
		}
	}

	return data
}

// BenchmarkFit measures Fit over a dataset of about benchComparisons
// comparisons and ties between benchCompetitors competitors, to the default
// tolerance, the tie parameter included.
func BenchmarkFit(b *testing.B) {
	b.ReportAllocs()

	data := recordBenchComparisons(b)

	var fitted Result[int]

	for b.Loop() {
		result, err := Fit(data)
		if err != nil {
			fitted = Result[int]{}

			break
		}

		fitted = result
	}

	if len(fitted.Skills) != benchCompetitors {
		b.Fatalf("Fit returned %d skills, want %d", len(fitted.Skills), benchCompetitors)
	}
}
