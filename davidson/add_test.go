package davidson

import (
	"errors"
	"testing"
)

// TestAdd_RejectsSelfComparison checks that Add and AddTie reject a competitor
// compared with itself and record nothing.
func TestAdd_RejectsSelfComparison(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		record func(*Dataset[string]) error
	}{
		{"Add", func(d *Dataset[string]) error { return d.Add("a", "a") }},
		{"AddTie", func(d *Dataset[string]) error { return d.AddTie("b", "b") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data := NewDataset[string]()

			err := tc.record(data)
			if !errors.Is(err, ErrSelfComparison) {
				t.Errorf("got %v, want ErrSelfComparison", err)
			}

			if games, names := data.Games(), data.Competitors(); games != 0 || len(names) != 0 {
				t.Errorf("Games() = %d and Competitors() = %v, want 0 and none", games, names)
			}
		})
	}
}
