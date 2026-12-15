// This file checks that Add rejects a self-comparison: it names the competitor and records nothing.

package bradleyterry

import (
	"errors"
	"testing"
)

func TestAdd_RejectsSelfComparison(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		competitor string
	}{
		{"same competitor", "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data := NewDataset[string]()
			if err := data.Add(tt.competitor, tt.competitor); !errors.Is(err, ErrSelfComparison) {
				t.Fatalf("Add(%s, %s) error = %v, want %v", tt.competitor, tt.competitor, err, ErrSelfComparison)
			}

			if games := data.Games(); games != 0 {
				t.Errorf("after the rejected Add: Games() = %d, want 0", games)
			}

			if competitors := data.Competitors(); len(competitors) != 0 {
				t.Errorf("after the rejected Add: Competitors() = %v, want none", competitors)
			}
		})
	}
}
