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

	result, err := davidson.Fit(&data)
	if err != nil {
		t.Fatalf("Fit of the zero-value dataset = %v, want a result", err)
	}

	if len(result.Skills) != 3 {
		t.Errorf("len(result.Skills) = %d, want 3", len(result.Skills))
	}

	if result.Tie <= 0 {
		t.Errorf("result.Tie = %v, want a positive tie parameter", result.Tie)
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
