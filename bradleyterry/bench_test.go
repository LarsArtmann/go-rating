// This file benchmarks a fit over a dataset of recorded comparisons.

package bradleyterry

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchComparisons is the number of comparisons a benchmark dataset is built with before the timed loop.
	benchComparisons = 400
)

// recordBenchComparisons returns a fresh dataset with about benchComparisons
// comparisons recorded into it, between benchCompetitors competitors, built
// from the index i with the deterministic pattern winner i % 20, loser
// (i*7+3) % 20 when the two differ, so that every competitor wins and loses.
func recordBenchComparisons(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()

	for i := range benchComparisons {
		winner := i % benchCompetitors
		loser := (i*7 + 3) % benchCompetitors

		if winner == loser {
			continue
		}

		if err := data.Add(winner, loser); err != nil {
			tb.Fatalf("Add(%d, %d) = %v, want nil", winner, loser, err)
		}
	}

	return data
}

// BenchmarkFit measures Fit over a dataset of about benchComparisons
// comparisons between benchCompetitors competitors, to the default tolerance.
func BenchmarkFit(b *testing.B) {
	b.ReportAllocs()

	data := recordBenchComparisons(b)

	var fitted map[int]Skill

	for b.Loop() {
		result, err := Fit(data)
		if err != nil {
			fitted = nil

			break
		}

		fitted = result
	}

	if len(fitted) != benchCompetitors {
		b.Fatalf("Fit returned %d skills, want %d", len(fitted), benchCompetitors)
	}
}
