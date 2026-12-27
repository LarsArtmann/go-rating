// This file benchmarks a fit over a dataset of recorded comparisons and ties.

package davidson

import "testing"

const (
	// benchCompetitors is the number of competitors every benchmark dataset holds.
	benchCompetitors = 20
	// benchRounds is the number of rounds a benchmark dataset is built with: in round r, every competitor meets the one benchRounds places after it, so each meets every other once.
	benchRounds = benchCompetitors - 1
	// benchTieEvery is the distance between two rounds of ties: every round whose index is a multiple of it is recorded as ties.
	benchTieEvery = 5
)

// recordBenchComparisons returns a fresh dataset with one comparison between
// every two of benchCompetitors competitors: in round r, competitor i beats
// competitor (i+1+r) % 20, so every competitor wins and loses and the
// comparisons link every competitor to every other; every benchTieEvery-th
// round is recorded as ties between the same pairs instead.
func recordBenchComparisons(tb testing.TB) *Dataset[int] {
	tb.Helper()

	data := NewDataset[int]()

	for round := range benchRounds {
		if err := recordBenchRound(data, round, tb); err != nil {
			tb.Fatalf("round %d = %v, want nil", round, err)
		}
	}

	return data
}

// recordBenchRound records round round into data: every competitor against
// the one benchRounds places after it, as ties when the round is a multiple
// of benchTieEvery and as wins of the first competitor otherwise.
func recordBenchRound[K comparable](data *Dataset[K], round int, tb testing.TB) error {
	tb.Helper()

	for first := range benchCompetitors {
		second := (first + 1 + round) % benchCompetitors

		var err error

		if round%benchTieEvery == 0 {
			err = data.AddTie(any(first).(K), any(second).(K))
		} else {
			err = data.Add(any(first).(K), any(second).(K))
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// BenchmarkFit measures Fit over a dataset of one comparison between every
// two of benchCompetitors competitors, a fifth of the rounds as ties, to the
// default tolerance, the tie parameter included.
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

		fitted = result.Skills
	}

	if len(fitted) != benchCompetitors {
		b.Fatalf("Fit returned %d skills, want %d", len(fitted), benchCompetitors)
	}
}
