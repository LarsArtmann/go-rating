package rating

import "testing"

// BenchmarkCheckMatch measures CheckMatch on a three-sided match that carries
// ranks and full weights, the validation every rate call runs first.
func BenchmarkCheckMatch(b *testing.B) {
	b.ReportAllocs()

	m := Match{
		Ranks:   []int{2, 0, 1},
		Weights: [][]float64{{1}, {1}, {1}},
	}
	members := []int{1, 1, 1}

	var err error

	for b.Loop() {
		err = CheckMatch(members, m)
	}

	if err != nil {
		b.Fatalf("CheckMatch returned error: %v", err)
	}
}

// BenchmarkPairwise_Rate measures Rate of Pairwise over the package's test
// duel on a three-sided match whose ranks reorder the play.
func BenchmarkPairwise_Rate(b *testing.B) {
	b.ReportAllocs()

	system := Pairwise(newTallyDuel(10))
	skills := newcomers(newTallyDuel(10), 3)
	m := Match{Ranks: []int{2, 0, 1}}

	var rated []tally

	var err error

	for b.Loop() {
		rated, err = system.Rate(skills, m)
	}

	if err != nil {
		b.Fatalf("Rate returned error: %v", err)
	}

	if len(rated) != len(skills) {
		b.Fatalf("Rate returned %d skills, want %d", len(rated), len(skills))
	}
}

// BenchmarkTable_Record measures Record on a table built by NewTable with the
// test duel, recording the same three known competitors every iteration.
func BenchmarkTable_Record(b *testing.B) {
	b.ReportAllocs()

	table := NewTable[string](newTallyDuel(10))
	keys := []string{"a", "b", "c"}
	m := Match{Ranks: []int{2, 0, 1}}

	var err error

	for b.Loop() {
		_, err = table.Record(keys, m)
	}

	if err != nil {
		b.Fatalf("Record returned error: %v", err)
	}
}
