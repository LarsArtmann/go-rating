package rating

import (
	"errors"
	"math"
	"testing"
)

// TestTableInvalidKey checks that a key which does not compare equal to
// itself, a NaN float here, is rejected before anything changes in the table:
// Set, Record and RecordTeams answer with ErrInvalidKey, and the table stays
// empty, so no row appears that Known would deny.
func TestTableInvalidKey(t *testing.T) {
	t.Parallel()

	nan := math.NaN()

	tests := []struct {
		name   string
		system System[tally]
		reject func(table *Table[float64, tally]) error
	}{
		{
			name:   "Set",
			system: newTallyDuel(10),
			reject: func(table *Table[float64, tally]) error {
				return table.Set(nan, tally{Points: 5})
			},
		},
		{
			name:   "Record",
			system: newTallyDuel(10),
			reject: func(table *Table[float64, tally]) error {
				_, err := table.Record([]float64{nan, nan}, Match{})

				return err
			},
		},
		{
			name:   "RecordTeams",
			system: teamDuel{newTallyDuel(10)},
			reject: func(table *Table[float64, tally]) error {
				_, err := table.RecordTeams([][]float64{{nan}, {nan}}, Match{})

				return err
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			table := NewTable[float64, tally](tc.system)

			if err := tc.reject(table); !errors.Is(err, ErrInvalidKey) {
				t.Fatalf("error = %v, want one that matches %v", err, ErrInvalidKey)
			}

			checkEmptyTable(t, table)
		})
	}
}

// checkEmptyTable fails t unless table knows no competitor at all.
func checkEmptyTable(t *testing.T, table *Table[float64, tally]) {
	t.Helper()

	if got := table.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}

	if standings := table.Standings(); len(standings) != 0 {
		t.Errorf("Standings = %v, want none", standings)
	}
}
