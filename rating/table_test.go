package rating

import (
	"errors"
	"fmt"
	"testing"
)

// teamDuel extends the test duel with team rating: every member of the first
// team gains one point and every member of the second team loses one point.
type teamDuel struct{ tallyDuel }

// Compile-time assertion: the team double provably satisfies the team adapter
// it is meant to exercise.
var _ TeamSystem[tally] = teamDuel{}

// RateTeams validates the match, then transfers one point per member from the
// second team to the first.
func (d teamDuel) RateTeams(teams [][]tally, m Match) ([][]tally, error) {
	if len(teams) != 2 {
		return nil, fmt.Errorf("team duel: %w: got %d teams, want 2", ErrUnsupported, len(teams))
	}

	members := make([]int, len(teams))
	for side, team := range teams {
		members[side] = len(team)
	}

	if err := CheckMatch(members, m); err != nil {
		return nil, fmt.Errorf("team duel: %w", err)
	}

	posterior := make([][]tally, len(teams))
	for side, team := range teams {
		shift := 1.0 - 2.0*float64(side)

		posterior[side] = make([]tally, len(team))
		for member, skill := range team {
			posterior[side][member] = tally{Points: skill.Points + shift}
		}
	}

	return posterior, nil
}

// checkSkill compares the table's view of one competitor with the expectation.
func checkSkill(t *testing.T, table *Table[string, tally], key string, want tally, wantKnown bool) {
	t.Helper()

	if got := table.Skill(key); got != want {
		t.Errorf("Skill(%q) = %v, want %v", key, got, want)
	}

	if got := table.Known(key); got != wantKnown {
		t.Errorf("Known(%q) = %v, want %v", key, got, wantKnown)
	}
}

// checkSnapshot compares a returned snapshot with the expected prior states.
func checkSnapshot(t *testing.T, got Snapshot[string, tally], want []Recorded[string, tally]) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("snapshot has %d records, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("snapshot[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestTableUnknownKey checks that an empty table reports every key as an
// unknown newcomer of the duel's start score.
func TestTableUnknownKey(t *testing.T) {
	table := NewTable[string, tally](newTallyDuel(10))
	checkSkill(t, table, "a", tally{Points: 10}, false)

	if got := table.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}

// TestTableRecordNewcomers records the first match of two newcomers: the
// snapshot holds both newcomer skills and the first side gains one point.
func TestTableRecordNewcomers(t *testing.T) {
	table := NewTable[string, tally](newTallyDuel(10))

	snapshot, err := table.Record([]string{"a", "b"}, Match{})
	if err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	checkSnapshot(t, snapshot, []Recorded[string, tally]{
		{Key: "a", Skill: tally{Points: 10}, Known: false},
		{Key: "b", Skill: tally{Points: 10}, Known: false},
	})
	checkSkill(t, table, "a", tally{Points: 11}, true)
	checkSkill(t, table, "b", tally{Points: 9}, true)

	if got := table.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

// TestTableRestoreNewcomers shows restore undoes the record exactly: both
// competitors are forgotten and a re-record reproduces the same snapshot.
func TestTableRestoreNewcomers(t *testing.T) {
	table := NewTable[string, tally](newTallyDuel(10))

	snapshot, err := table.Record([]string{"a", "b"}, Match{})
	if err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	table.Restore(snapshot)
	checkSkill(t, table, "a", tally{Points: 10}, false)
	checkSkill(t, table, "b", tally{Points: 10}, false)

	if got := table.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}

	again, err := table.Record([]string{"a", "b"}, Match{})
	if err != nil {
		t.Fatalf("repeated Record returned error: %v", err)
	}

	checkSnapshot(t, again, snapshot)
}

// TestTableRecordAfterSet records a match against a competitor with a stored
// skill: the snapshot keeps that skill and restore puts it back.
func TestTableRecordAfterSet(t *testing.T) {
	table := NewTable[string, tally](newTallyDuel(10))
	table.Set("a", tally{Points: 5})

	snapshot, err := table.Record([]string{"a", "c"}, Match{})
	if err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	checkSnapshot(t, snapshot, []Recorded[string, tally]{
		{Key: "a", Skill: tally{Points: 5}, Known: true},
		{Key: "c", Skill: tally{Points: 10}, Known: false},
	})
	checkSkill(t, table, "a", tally{Points: 6}, true)
	checkSkill(t, table, "c", tally{Points: 9}, true)
	table.Restore(snapshot)
	checkSkill(t, table, "a", tally{Points: 5}, true)
	checkSkill(t, table, "c", tally{Points: 10}, false)

	if got := table.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}

// TestTableRecordErrors rejects malformed matches without changing the table.
func TestTableRecordErrors(t *testing.T) {
	tests := []struct {
		name    string
		keys    []string
		wantErr error
	}{
		{"duplicate key", []string{"a", "a"}, ErrDuplicateKey},
		{"single side", []string{"a"}, ErrTooFewSides},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			table := NewTable[string, tally](newTallyDuel(10))
			table.Set("a", tally{Points: 5})

			snapshot, err := table.Record(tc.keys, Match{})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Record(%v) error = %v, want %v", tc.keys, err, tc.wantErr)
			}

			if snapshot != nil {
				t.Errorf("Record(%v) snapshot = %v, want nil", tc.keys, snapshot)
			}

			checkSkill(t, table, "a", tally{Points: 5}, true)

			if got := table.Len(); got != 1 {
				t.Errorf("Len() = %d, want 1", got)
			}
		})
	}
}

// setCase is one Set call: a key and the points stored for it.
type setCase struct {
	key    string
	points float64
}

// TestTableStandings ranks known competitors by descending score; ties keep
// the order in which the competitors were first seen.
func TestTableStandings(t *testing.T) {
	tests := []struct {
		name string
		sets []setCase
		want []string
	}{
		{"descending scores", []setCase{{"a", 11}, {"b", 9}}, []string{"a", "b"}},
		{"tie keeps first seen order", []setCase{{"a", 11}, {"c", 9}, {"d", 9}}, []string{"a", "c", "d"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			table := NewTable[string, tally](newTallyDuel(10))
			for _, set := range tc.sets {
				table.Set(set.key, tally{Points: set.points})
			}

			standings := table.Standings()
			if len(standings) != len(tc.want) {
				t.Fatalf("Standings length = %d, want %d", len(standings), len(tc.want))
			}

			for i, key := range tc.want {
				if standings[i].Key != key {
					t.Errorf("Standings[%d] = %v, want %v", i, standings[i].Key, key)
				}
			}
		})
	}
}

// TestTableRecordTeamsNotTeamSystem rejects team matches on a system that
// cannot rate teams.
func TestTableRecordTeamsNotTeamSystem(t *testing.T) {
	table := NewTable[string, tally](newTallyDuel(10))

	snapshot, err := table.RecordTeams([][]string{{"a"}, {"b"}}, Match{})
	if !errors.Is(err, ErrNotTeamSystem) {
		t.Fatalf("RecordTeams error = %v, want %v", err, ErrNotTeamSystem)
	}

	if snapshot != nil {
		t.Errorf("RecordTeams snapshot = %v, want nil", snapshot)
	}

	if got := table.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}

// TestTableRecordTeams rates a team of one against a team of two: the
// snapshot lists all three members in team-then-member order and the winners
// gain what the losers lose.
func TestTableRecordTeams(t *testing.T) {
	table := NewTable[string, tally](teamDuel{newTallyDuel(10)})

	snapshot, err := table.RecordTeams([][]string{{"x"}, {"y", "z"}}, Match{})
	if err != nil {
		t.Fatalf("RecordTeams returned error: %v", err)
	}

	checkSnapshot(t, snapshot, []Recorded[string, tally]{
		{Key: "x", Skill: tally{Points: 10}, Known: false},
		{Key: "y", Skill: tally{Points: 10}, Known: false},
		{Key: "z", Skill: tally{Points: 10}, Known: false},
	})
	checkSkill(t, table, "x", tally{Points: 11}, true)
	checkSkill(t, table, "y", tally{Points: 9}, true)
	checkSkill(t, table, "z", tally{Points: 9}, true)

	if got := table.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
}

// TestTableRestoreTeams forgets every member of a restored team match.
func TestTableRestoreTeams(t *testing.T) {
	table := NewTable[string, tally](teamDuel{newTallyDuel(10)})

	snapshot, err := table.RecordTeams([][]string{{"x"}, {"y", "z"}}, Match{})
	if err != nil {
		t.Fatalf("RecordTeams returned error: %v", err)
	}

	table.Restore(snapshot)

	for _, key := range []string{"x", "y", "z"} {
		checkSkill(t, table, key, tally{Points: 10}, false)
	}

	if got := table.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}
