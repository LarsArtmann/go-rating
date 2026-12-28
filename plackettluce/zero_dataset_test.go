package plackettluce_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/plackettluce"
)

// TestDatasetZeroValueRecords proves that a Dataset at its zero value records
// rankings and fits: recording works without a constructor, the nil pointer is
// the only broken state.
func TestDatasetZeroValueRecords(t *testing.T) {
	t.Parallel()

	var data plackettluce.Dataset[string]

	for _, order := range [][]string{{"a", "b", "c"}, {"b", "c", "a"}, {"c", "a", "b"}} {
		if err := data.AddRanking(order); err != nil {
			t.Fatalf("AddRanking(%v) on the zero value = %v, want nil", order, err)
		}
	}

	skills, err := plackettluce.Fit(&data)
	if err != nil {
		t.Fatalf("Fit of the zero-value dataset = %v, want skills", err)
	}

	if len(skills) != 3 {
		t.Fatalf("len(skills) = %d, want 3", len(skills))
	}

	for _, competitor := range []string{"a", "b", "c"} {
		if score := skills[competitor].Score(); !mathx.Finite(score) {
			t.Errorf("Score() of %q = %v, want a finite value", competitor, score)
		}
	}
}

// TestNilDatasetPanics proves the other half of the claim: recording on the
// nil pointer panics on the first AddRanking.
func TestNilDatasetPanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("AddRanking on a nil Dataset did not panic")
		}
	}()

	var data *plackettluce.Dataset[string]

	_ = data.AddRanking([]string{"a", "b"})
}
