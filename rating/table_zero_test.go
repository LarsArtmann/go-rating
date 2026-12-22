package rating

import (
	"reflect"
	"testing"
)

// TestTableWithoutConstructorRatesLikeNewTable proves that a Table no
// constructor built rates as soon as it holds a system: its positions map is
// nil until the first store, and from then on it answers exactly what a table
// of NewTable answers, after a Record and after the Restore of its snapshot.
func TestTableWithoutConstructorRatesLikeNewTable(t *testing.T) {
	t.Parallel()

	unbuilt := Table[string, tally]{system: newTallyDuel(10), entries: nil, positions: nil, knownCount: 0}
	built := NewTable[string, tally](newTallyDuel(10))

	unbuilt.Set("a", tally{Points: 5})
	built.Set("a", tally{Points: 5})

	unbuiltSnapshot, unbuiltErr := unbuilt.Record([]string{"a", "b"}, Match{})
	builtSnapshot, builtErr := built.Record([]string{"a", "b"}, Match{})

	if unbuiltErr != nil || builtErr != nil {
		t.Fatalf("Record returned an error: unbuilt %v, built %v", unbuiltErr, builtErr)
	}

	if !reflect.DeepEqual(unbuiltSnapshot, builtSnapshot) {
		t.Errorf("snapshot = %v, want %v", unbuiltSnapshot, builtSnapshot)
	}

	if !reflect.DeepEqual(unbuilt.Standings(), built.Standings()) {
		t.Errorf("standings = %v, want %v", unbuilt.Standings(), built.Standings())
	}

	unbuilt.Restore(unbuiltSnapshot)
	built.Restore(builtSnapshot)

	if !reflect.DeepEqual(unbuilt.Standings(), built.Standings()) || unbuilt.Len() != built.Len() {
		t.Errorf("after Restore: standings = %v and Len = %d, want %v and %d",
			unbuilt.Standings(), unbuilt.Len(), built.Standings(), built.Len())
	}
}
