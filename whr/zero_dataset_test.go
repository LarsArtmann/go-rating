package whr_test

import (
	"testing"

	"github.com/larsartmann/go-rating/whr"
)

// TestDatasetZeroValueRecords proves that a Dataset at its zero value records
// games and fits: recording works without a constructor, the nil pointer is
// the only broken state.
func TestDatasetZeroValueRecords(t *testing.T) {
	t.Parallel()

	var data whr.Dataset[string]
	if err := data.AddGame(0, "a", "b"); err != nil {
		t.Fatalf("AddGame on the zero value = %v, want nil", err)
	}

	ratings, err := whr.Fit(&data)
	if err != nil {
		t.Fatalf("Fit of the zero-value dataset = %v, want ratings", err)
	}

	on, ok := ratings.On("a", 0)
	if !ok || on.Rating <= 0 {
		t.Errorf("On(a, 0) = %v, %v, want a positive rating", on, ok)
	}
}

// TestNilDatasetPanics proves the other half of the claim: recording on the
// nil pointer panics on the first AddGame.
func TestNilDatasetPanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("AddGame on a nil Dataset did not panic")
		}
	}()

	var data *whr.Dataset[string]

	_ = data.AddGame(0, "a", "b")
}
