// This file tests the ledger with teams: RecordTeams, RestoreTeams, and the guard against a system that returns the wrong number of skills.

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

// TestTableRecordTeamsNotTeamSystem rejects team matches on a system that
// cannot rate teams.
func TestTableRecordTeamsNotTeamSystem(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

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
	t.Parallel()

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

// shortDuel rates every match but returns one skill too few: its Rate drops
// the last posterior skill.
type shortDuel struct{ tallyDuel }

// longDuel rates every match but returns one skill too many: its Rate
// appends one extra skill.
type longDuel struct{ tallyDuel }

// singleTeamDuel rates every team match but returns one team instead of two.
type singleTeamDuel struct{ teamDuel }

// wideTeamDuel rates every team match but returns the first team with one
// member too many.
type wideTeamDuel struct{ teamDuel }

// Compile-time assertions: the miscounting stubs provably satisfy the
// interfaces whose result-count guards they are meant to exercise.
var (
	_ System[tally]     = shortDuel{}
	_ System[tally]     = longDuel{}
	_ TeamSystem[tally] = singleTeamDuel{}
	_ TeamSystem[tally] = wideTeamDuel{}
)

// Rate delegates to the duel, then drops the last posterior skill.
func (d shortDuel) Rate(skills []tally, m Match) ([]tally, error) {
	posterior, err := d.tallyDuel.Rate(skills, m)
	if err != nil {
		return nil, err
	}

	return posterior[:len(posterior)-1], nil
}

// Rate delegates to the duel, then appends one extra skill.
func (d longDuel) Rate(skills []tally, m Match) ([]tally, error) {
	posterior, err := d.tallyDuel.Rate(skills, m)
	if err != nil {
		return nil, err
	}

	return append(posterior, tally{Points: 0}), nil
}

// RateTeams delegates to the team duel, then drops the last team.
func (d singleTeamDuel) RateTeams(teams [][]tally, m Match) ([][]tally, error) {
	posterior, err := d.teamDuel.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	return posterior[:len(posterior)-1], nil
}

// RateTeams delegates to the team duel, then appends one extra skill to the
// first team.
func (d wideTeamDuel) RateTeams(teams [][]tally, m Match) ([][]tally, error) {
	posterior, err := d.teamDuel.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	posterior[0] = append(posterior[0], tally{Points: 0})

	return posterior, nil
}

// TestTableResultCount rejects system results whose shape does not match the
// match: the error wraps ErrResultCount, the snapshot is nil and the table
// keeps its prior state, with a known competitor keeping its stored skill and
// a newcomer staying unknown.
func TestTableResultCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		system System[tally]
		record func(table *Table[string, tally]) (Snapshot[string, tally], error)
	}{
		{
			name:   "duel result has one skill too few",
			system: shortDuel{newTallyDuel(10)},
			record: func(table *Table[string, tally]) (Snapshot[string, tally], error) {
				return table.Record([]string{"a", "b"}, Match{})
			},
		},
		{
			name:   "duel result has one skill too many",
			system: longDuel{newTallyDuel(10)},
			record: func(table *Table[string, tally]) (Snapshot[string, tally], error) {
				return table.Record([]string{"a", "b"}, Match{})
			},
		},
		{
			name:   "team result has one team too few",
			system: singleTeamDuel{teamDuel{newTallyDuel(10)}},
			record: func(table *Table[string, tally]) (Snapshot[string, tally], error) {
				return table.RecordTeams([][]string{{"a"}, {"b"}}, Match{})
			},
		},
		{
			name:   "team result has one team with one skill too many",
			system: wideTeamDuel{teamDuel{newTallyDuel(10)}},
			record: func(table *Table[string, tally]) (Snapshot[string, tally], error) {
				return table.RecordTeams([][]string{{"a"}, {"b"}}, Match{})
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			table := NewTable[string, tally](tc.system)
			table.Set("a", tally{Points: 5})

			snapshot, err := tc.record(table)
			if !errors.Is(err, ErrResultCount) {
				t.Fatalf("record error = %v, want %v", err, ErrResultCount)
			}

			if snapshot != nil {
				t.Errorf("record snapshot = %v, want nil", snapshot)
			}

			checkSkill(t, table, "a", tally{Points: 5}, true)
			checkSkill(t, table, "b", tally{Points: 10}, false)

			if got := table.Len(); got != 1 {
				t.Errorf("Len() = %d, want 1", got)
			}
		})
	}
}
