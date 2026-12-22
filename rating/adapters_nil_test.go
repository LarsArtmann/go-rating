package rating_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// checkNilSystem fails t unless err matches ErrNilSystem and the rejected
// call returned no slice: nilResult says whether its result is nil.
func checkNilSystem(t *testing.T, err error, nilResult bool) {
	t.Helper()

	if !errors.Is(err, rating.ErrNilSystem) {
		t.Fatalf("error = %v, want one that matches %v", err, rating.ErrNilSystem)
	}

	if !nilResult {
		t.Error("result is not nil, want no slice on error")
	}
}

// TestPairwiseNilSystemRate checks that Rate of a pairwise system built
// without a duel answers with ErrNilSystem and a nil slice instead of a
// panic, whether the duel is a nil interface or a typed nil pointer, and
// before the match is checked.
func TestPairwiseNilSystemRate(t *testing.T) {
	t.Parallel()

	newcomer := elo.Default().Newcomer()

	tests := []struct {
		name   string
		duel   rating.Duel[elo.Skill]
		skills []elo.Skill
	}{
		{"nil duel", nil, []elo.Skill{newcomer, newcomer}},
		{"nil duel before the match is checked", nil, nil},
		{"nil pointer duel", (*elo.Elo)(nil), []elo.Skill{newcomer, newcomer}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := rating.Pairwise(tc.duel).Rate(tc.skills, rating.Match{})
			checkNilSystem(t, err, got == nil)
		})
	}
}

// TestPairwiseNilSystemNewcomer checks that Newcomer of a pairwise system
// built without a duel is the zero skill instead of a panic.
func TestPairwiseNilSystemNewcomer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		duel rating.Duel[elo.Skill]
	}{
		{"nil duel", nil},
		{"nil pointer duel", (*elo.Elo)(nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := rating.Pairwise(tc.duel).Newcomer(); got != (elo.Skill{}) {
				t.Errorf("Newcomer = %v, want the zero skill", got)
			}
		})
	}
}

// TestPairwiseBuiltDuel checks that a duel a constructor built still rates
// through Pairwise as before: with the classic settings of the Elo system two
// equal newcomers end sixteen points apart after a win and unchanged after a
// draw.
func TestPairwiseBuiltDuel(t *testing.T) {
	t.Parallel()

	system := elo.Default()

	tests := []struct {
		name  string
		match rating.Match
		want  []elo.Skill
	}{
		{"zero match", rating.Match{}, []elo.Skill{{Rating: 1516}, {Rating: 1484}}},
		{"tie", rating.Tie(2), []elo.Skill{{Rating: 1500}, {Rating: 1500}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			skills := []elo.Skill{system.Newcomer(), system.Newcomer()}

			got, err := rating.Pairwise(system).Rate(skills, tc.match)
			if err != nil {
				t.Fatalf("Rate returned error: %v", err)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("Rate = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestEraseNilSystemRate checks that Rate of an erased system built without
// a system answers with ErrNilSystem and a nil slice instead of a panic,
// whether the system is a nil interface or a typed nil pointer, and before
// the skills are checked.
func TestEraseNilSystemRate(t *testing.T) {
	t.Parallel()

	newcomer := elo.Default().Newcomer()

	tests := []struct {
		name   string
		system rating.Any
		skills []rating.Skill
	}{
		{"nil system", rating.Erase[elo.Skill](nil), []rating.Skill{newcomer, newcomer}},
		{"nil system before the skills are checked", rating.Erase[elo.Skill](nil), nil},
		{"nil pointer system", rating.Erase[elo.Skill]((*elo.Elo)(nil)), []rating.Skill{newcomer, newcomer}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.system.Rate(tc.skills, rating.Match{})
			checkNilSystem(t, err, got == nil)
		})
	}
}

// TestEraseNilSystemNewcomer checks that Newcomer of an erased system built
// without a system is nil instead of a panic.
func TestEraseNilSystemNewcomer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		system rating.Any
	}{
		{"nil system", rating.Erase[elo.Skill](nil)},
		{"nil pointer system", rating.Erase[elo.Skill]((*elo.Elo)(nil))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.system.Newcomer(); got != nil {
				t.Errorf("Newcomer = %v, want nil", got)
			}
		})
	}
}

// TestEraseBuiltSystem checks that a system a constructor built still rates
// through Erase as before: Newcomer passes through, and two equal newcomers
// end sixteen points apart after a win.
func TestEraseBuiltSystem(t *testing.T) {
	t.Parallel()

	system := rating.Erase(elo.Default())
	newcomer := system.Newcomer()

	got, err := system.Rate([]rating.Skill{newcomer, newcomer}, rating.Match{})
	if err != nil {
		t.Fatalf("Rate returned error: %v", err)
	}

	want := []rating.Skill{elo.Skill{Rating: 1516}, elo.Skill{Rating: 1484}}
	if !slices.Equal(got, want) {
		t.Errorf("Rate = %v, want %v", got, want)
	}
}

// TestTableNilSystem checks that a table built without a system answers like
// an empty table instead of panicking: Record and RecordTeams reject with
// ErrNilSystem and a nil snapshot, and an unknown competitor has no skill.
func TestTableNilSystem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		system rating.System[elo.Skill]
	}{
		{"nil system", nil},
		{"nil pointer system", (*elo.Elo)(nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			table := rating.NewTable[string, elo.Skill](tc.system)
			m := rating.Match{Ranks: []int{0, 1}}

			snapshot, err := table.Record([]string{"a", "b"}, m)
			checkNilSystem(t, err, snapshot == nil)

			teams, err := table.RecordTeams([][]string{{"a"}, {"b"}}, m)
			checkNilSystem(t, err, teams == nil)

			if got := table.Skill("a"); got != (elo.Skill{}) {
				t.Errorf("Skill = %v, want the zero skill", got)
			}

			if table.Known("a") {
				t.Error("Known = true, want false")
			}

			if got := table.Len(); got != 0 {
				t.Errorf("Len() = %d, want 0", got)
			}
		})
	}
}

// TestTableZeroValueMatchesNewTable checks that the zero value of Table
// needs no constructor to behave like a table of NewTable without a system:
// Set stores the skill, Record answers the same error and no snapshot, and
// the questions about competitors agree, with the stored skill kept.
func TestTableZeroValueMatchesNewTable(t *testing.T) {
	t.Parallel()

	var zero rating.Table[string, elo.Skill]

	built := rating.NewTable[string, elo.Skill](nil)

	newcomer := elo.Default().Newcomer()
	zero.Set("a", newcomer)
	built.Set("a", newcomer)

	m := rating.Match{Ranks: []int{0, 1}}

	zeroSnapshot, zeroErr := zero.Record([]string{"a", "b"}, m)
	builtSnapshot, builtErr := built.Record([]string{"a", "b"}, m)

	checkNilSystem(t, zeroErr, zeroSnapshot == nil)
	checkNilSystem(t, builtErr, builtSnapshot == nil)

	if zeroErr.Error() != builtErr.Error() {
		t.Errorf("Record error of the zero value = %q, want %q", zeroErr.Error(), builtErr.Error())
	}

	if zero.Skill("a") != built.Skill("a") || zero.Skill("a") != newcomer {
		t.Errorf("Skill of the zero value = %v, want %v", zero.Skill("a"), newcomer)
	}

	if zero.Known("a") != built.Known("a") || zero.Known("b") != built.Known("b") {
		t.Error("Known of the zero value differs from a table of NewTable")
	}

	if zero.Len() != built.Len() {
		t.Errorf("Len() of the zero value = %d, want %d", zero.Len(), built.Len())
	}

	if !reflect.DeepEqual(zero.Standings(), built.Standings()) {
		t.Errorf("Standings of the zero value = %v, want %v", zero.Standings(), built.Standings())
	}
}

// TestNilTablePanics proves the documented limit of a Table: the nil pointer
// is not usable, and Record on it panics.
func TestNilTablePanics(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Error("Record on a nil *Table did not panic")
		}
	}()

	var table *rating.Table[string, elo.Skill]

	_, _ = table.Record([]string{"a", "b"}, rating.Match{})
}
