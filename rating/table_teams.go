// This file holds the team match of a Table: RecordTeams and the checks of
// what the system returns for teams.

package rating

import (
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// RecordTeams applies m, a match with one team per entry of teams, and
// returns the competitors' prior state in team-then-member order. A table
// that rates with no system returns an error wrapping ErrNilSystem before
// the teams are looked at. It returns an error wrapping ErrNotTeamSystem
// when the system cannot rate teams, ErrInvalidKey when a key does not
// compare equal to itself, such as a NaN float, ErrDuplicateKey when a
// competitor plays on two sides, and ErrResultCount when the system returns
// a different number of teams or skills than the teams have members; the
// table is then unchanged and the snapshot is nil.
func (t *Table[K, S]) RecordTeams(teams [][]K, m Match) (Snapshot[K, S], error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	teamSystem, ok := t.system.(TeamSystem[S])
	if !ok {
		return nil, errorcontext.Of(ErrNotTeamSystem,
			"%T does not rate teams, but RecordTeams needs a system that does", t.system)
	}

	prior, err := t.teamPriors(teams)
	if err != nil {
		return nil, err
	}

	posterior, err := teamSystem.RateTeams(nestRecorded(prior, teams), m)
	if err != nil {
		return nil, err
	}

	if err := checkTeamResultCount(posterior, teams); err != nil {
		return nil, err
	}

	t.apply(flatten(teams), flatten(posterior))

	return prior, nil
}

// flatten concatenates what every team holds, in team order.
func flatten[T any](teams [][]T) []T {
	return slices.Concat(teams...)
}

// teamPriors returns the recorded state of every member of teams, in
// team-then-member order, or an error wrapping ErrInvalidKey for a key that
// no table can find again, which names the team and the member, or one
// wrapping ErrDuplicateKey when a competitor plays on two sides.
func (t *Table[K, S]) teamPriors(teams [][]K) (Snapshot[K, S], error) {
	if err := checkTeamKeys(teams); err != nil {
		return nil, err
	}

	return t.priors(flatten(teams))
}

// nestRecorded splits a snapshot into one slice per team, following the
// member counts of teams.
func nestRecorded[K comparable, S Skill](snapshot Snapshot[K, S], teams [][]K) [][]S {
	nested := make([][]S, len(teams))

	next := 0
	for i, team := range teams {
		nested[i] = flattenRecorded(snapshot[next : next+len(team)])
		next += len(team)
	}

	return nested
}

// resultCountError wraps ErrResultCount with how many skills or teams the
// system returned and how many sides the match has.
func resultCountError(thing string, want, got int) error {
	return errorcontext.Of(ErrResultCount, "the system returned %s, but the match has %s",
		errorcontext.Count(got, thing), errorcontext.Count(want, "side"))
}

// checkTeamResultCount reports whether posterior holds one skill team per
// team and one skill per member, wrapping ErrResultCount when it does not.
func checkTeamResultCount[K comparable, S Skill](posterior [][]S, teams [][]K) error {
	if len(posterior) != len(teams) {
		return resultCountError("team", len(teams), len(posterior))
	}

	for i, team := range teams {
		if len(posterior[i]) != len(team) {
			return errorcontext.Of(ErrResultCount, "the system returned %s for team %d, but the team has %s",
				errorcontext.Count(len(posterior[i]), "skill"), i, errorcontext.Count(len(team), "member"))
		}
	}

	return nil
}
