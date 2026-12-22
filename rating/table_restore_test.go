package rating

import "testing"

// TestTableRestoreStaleSnapshot pins the limit of Restore that its doc comment
// states: only the latest snapshot undoes a recording. The snapshot of an
// older match restores what that match saw and leaves every later posterior
// as it is, although that posterior was computed from the skill the snapshot
// puts back. After a wins against b and then against c, restoring the first
// match forgets a and b and leaves c with the skill it got from the a that is
// no longer known.
func TestTableRestoreStaleSnapshot(t *testing.T) {
	t.Parallel()

	table := NewTable[string, tally](newTallyDuel(10))

	first, err := table.Record([]string{"a", "b"}, Match{})
	if err != nil {
		t.Fatalf("first Record returned error: %v", err)
	}

	if _, err := table.Record([]string{"a", "c"}, Match{}); err != nil {
		t.Fatalf("second Record returned error: %v", err)
	}

	checkSkill(t, table, "a", tally{Points: 12}, true)
	checkSkill(t, table, "c", tally{Points: 9}, true)

	table.Restore(first)

	checkSkill(t, table, "a", tally{Points: 10}, false)
	checkSkill(t, table, "b", tally{Points: 10}, false)
	checkSkill(t, table, "c", tally{Points: 9}, true)

	if got := table.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1, that of c alone", got)
	}

	if standings := table.Standings(); len(standings) != 1 || standings[0].Key != "c" {
		t.Errorf("Standings = %v, want c alone", standings)
	}
}
