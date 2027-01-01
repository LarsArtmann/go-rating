package davidson_test

import (
	"testing"

	"github.com/larsartmann/go-rating/davidson"
)

// TestDatasetZeroValueRecords proves that a Dataset at its zero value records
// games and fits: recording works without a constructor, the nil pointer is
// the only broken state.
func TestDatasetZeroValueRecords(t *testing.T) {
	t.Parallel()

	var data davidson.Dataset[string]
	if err := data.Add("a", "b"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	if err := data.Add("b", "c"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	if err := data.Add("c", "a"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	if err := data.AddTie("a", "b"); err != nil {
		t.Fatalf("AddTie on the zero value = %v, want nil", err)
	}

	skills, tie, err := davidson.Fit(&data)
	if err != nil {
		t.Fatalf("Fit of the zero-value dataset = %v, want a result", err)
	}

	if len(skills) != 3 {
		t.Errorf("len(skills) = %d, want 3", len(skills))
	}

	if tie <= 0 {
		t.Errorf("tie = %v, want a positive tie parameter", tie)
	}
}

// TestNilDatasetPanics proves the other half of the claim: recording on the
// nil pointer panics on the first Add.
func TestNilDatasetPanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("Add on a nil Dataset did not panic")
		}
	}()

	var data *davidson.Dataset[string]

	_ = data.Add("a", "b")
}
