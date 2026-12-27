// This file benchmarks a fit over a dataset of recorded rankings.

package plackettluce

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchRankings is the number of full rankings a benchmark dataset is built with before the timed loop.
	benchRankings = 40
)

// recordBenchRankings returns a fresh dataset with benchRankings full
// rankings recorded into it, of benchCompetitors competitors: ranking r
// orders them by (c + r) % 20 ascending, so every competitor is first in
// some rankings and last in others.
func recordBenchRankings(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()
	order := make([]int, benchCompetitors)

	for r := range benchRankings {
		for competitor := range benchCompetitors {
			order[competitor] = (competitor + r) % benchCompetitors
		}

		if err := data.AddRanking(order); err != nil {
			tb.Fatalf("AddRanking of ranking %d = %v, want nil", r, err)
		}
	}

	return data
}

// BenchmarkFit measures Fit over a dataset of benchRankings full rankings of
// benchCompetitors competitors, to the default tolerance.
func BenchmarkFit(b *testing.B) {
	b.ReportAllocs()

	data := recordBenchRankings(b)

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
