// This file benchmarks a fit over a dataset of recorded comparisons.

package bradleyterry

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchRounds is the number of rounds a benchmark dataset is built with: in round r, every competitor meets the one benchRounds places after it, so each meets every other once.
	benchRounds = benchCompetitors - 1
)

// recordBenchComparisons returns a fresh dataset with one comparison between
// every two of benchCompetitors competitors: in round r, competitor i beats
// competitor (i+1+r) % 20, so every competitor wins and loses and the
// comparisons link every competitor to every other.
func recordBenchComparisons(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()

	for round := range benchRounds {
		for winner := range benchCompetitors {
			loser := (winner + 1 + round) % benchCompetitors

			if err := data.Add(winner, loser); err != nil {
				tb.Fatalf("Add(%d, %d) = %v, want nil", winner, loser, err)
			}
		}
	}

	return data
}

// BenchmarkFit measures Fit over a dataset of one comparison between every
// two of benchCompetitors competitors, to the default tolerance.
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
