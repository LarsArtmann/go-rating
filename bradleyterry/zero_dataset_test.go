package bradleyterry_test

import (
	"testing"

	"github.com/larsartmann/go-rating/bradleyterry"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// TestDatasetZeroValueRecords proves that a Dataset at its zero value records
// games and fits: recording works without a constructor, the nil pointer is
// the only broken state.
func TestDatasetZeroValueRecords(t *testing.T) {
	t.Parallel()

	var data bradleyterry.Dataset[string]
	if err := data.Add("a", "b"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	if err := data.Add("b", "c"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	if err := data.Add("c", "a"); err != nil {
		t.Fatalf("Add on the zero value = %v, want nil", err)
	}

	skills, err := bradleyterry.Fit(&data)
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
// nil pointer panics on the first Add.
func TestNilDatasetPanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("Add on a nil Dataset did not panic")
		}
	}()

	var data *bradleyterry.Dataset[string]

	_ = data.Add("a", "b")
}
