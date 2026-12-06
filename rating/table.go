package rating

import (
	"errors"
	"fmt"
	"sort"
)

// ErrDuplicateKey is returned when the same competitor appears on two sides
// of one match.
var ErrDuplicateKey = errors.New("rating: a competitor cannot appear on two sides")

// ErrNotTeamSystem is returned by RecordTeams when the table's system does
// not implement TeamSystem.
var ErrNotTeamSystem = errors.New("rating: the system does not rate teams")

// ErrResultCount is returned when a system returns a different number of
// skills than the match has sides, a different number of teams than the
// match has, or a team result with a different number of skills than the
// team has members.
var ErrResultCount = errors.New("rating: the system returned a different number of skills")

// Recorded is one competitor's state as it was before a match was recorded.
type Recorded[K comparable, S Skill] struct {
	// Key identifies the competitor.
	Key K
	// Skill is the competitor's skill before the match.
	Skill S
	// Known reports whether the competitor already had a skill; if not, Skill
	// is the system's newcomer skill.
	Known bool
}

// Snapshot is the prior state of every competitor of a match, in side order.
type Snapshot[K comparable, S Skill] []Recorded[K, S]

// Standing is one known competitor and the skill it is ranked on.
type Standing[K comparable, S Skill] struct {
	// Key identifies the competitor.
	Key K
	// Skill is the competitor's current skill.
	Skill S
}

// Table holds the current skill of every competitor and applies matches to
// it with its system. A Table is not safe for concurrent use.
type Table[K comparable, S Skill] struct {
	system System[S]
	skills map[K]S
	keys   []K
}

// NewTable returns an empty Table that rates with system.
func NewTable[K comparable, S Skill](system System[S]) *Table[K, S] {
	return &Table[K, S]{
		system: system,
		skills: make(map[K]S),
		keys:   nil,
	}
}

// Skill returns the stored skill of the competitor, or the newcomer skill
// when the competitor is unknown.
func (t *Table[K, S]) Skill(key K) S {
	if skill, ok := t.skills[key]; ok {
		return skill
	}

	return t.system.Newcomer()
}

// Known reports whether the competitor has a stored skill.
func (t *Table[K, S]) Known(key K) bool {
	_, ok := t.skills[key]

	return ok
}

// Len returns the number of known competitors.
func (t *Table[K, S]) Len() int {
	return len(t.skills)
}

// Set stores the skill of a competitor and marks it as known.
func (t *Table[K, S]) Set(key K, skill S) {
	t.store(key, skill)
}

// Record applies m, a match with one competitor per side in keys order, and
// returns the competitors' prior state. A key that appears twice returns
// ErrDuplicateKey; when the system rejects the match the table is unchanged
// and the snapshot is nil. It returns ErrResultCount when the system returns
// a different number of skills than there are sides; the table is then
// unchanged and the snapshot is nil as well.
func (t *Table[K, S]) Record(keys []K, m Match) (Snapshot[K, S], error) {
	prior, err := t.priors(keys)
	if err != nil {
		return nil, err
	}

	skills := flattenRecorded(prior)

	posterior, err := t.system.Rate(skills, m)
	if err != nil {
		return nil, fmt.Errorf("rating: the match was not rated: %w", err)
	}

	if len(posterior) != len(keys) {
		return nil, resultCountError(len(keys), len(posterior))
	}

	t.apply(keys, posterior)

	return prior, nil
}

// RecordTeams applies m, a match with one team per entry of teams, and
// returns the competitors' prior state in team-then-member order. It returns
// ErrNotTeamSystem when the system cannot rate teams, ErrDuplicateKey when a
// competitor plays on two sides, and ErrResultCount when the system returns
// a different number of teams or skills than the teams have members; the
// table is then unchanged and the snapshot is nil.
func (t *Table[K, S]) RecordTeams(teams [][]K, m Match) (Snapshot[K, S], error) {
	teamSystem, ok := t.system.(TeamSystem[S])
	if !ok {
		return nil, ErrNotTeamSystem
	}

	prior, err := t.priors(flattenKeys(teams))
	if err != nil {
		return nil, err
	}

	posterior, err := teamSystem.RateTeams(nestRecorded(prior, teams), m)
	if err != nil {
		return nil, fmt.Errorf("rating: the team match was not rated: %w", err)
	}

	if err := checkTeamResultCount(posterior, teams); err != nil {
		return nil, err
	}

	t.apply(flattenKeys(teams), flattenSkills(posterior))

	return prior, nil
}

// Restore writes every recorded skill back and forgets the competitors whose
// Known is false; it undoes the Record or RecordTeams call that produced
// the snapshot.
func (t *Table[K, S]) Restore(snapshot Snapshot[K, S]) {
	for _, recorded := range snapshot {
		if recorded.Known {
			t.store(recorded.Key, recorded.Skill)

			continue
		}

		t.forget(recorded.Key)
	}
}

// Standings returns the known competitors sorted by descending Score; equal
// scores keep the order in which the competitors were first seen.
func (t *Table[K, S]) Standings() []Standing[K, S] {
	standings := make([]Standing[K, S], 0, len(t.keys))
	for _, key := range t.keys {
		if skill, ok := t.skills[key]; ok {
			standings = append(standings, Standing[K, S]{Key: key, Skill: skill})
		}
	}

	byDescendingScore(standings)

	return standings
}

// prior returns the recorded state of one competitor.
func (t *Table[K, S]) prior(key K) Recorded[K, S] {
	skill, known := t.skills[key]
	if !known {
		skill = t.system.Newcomer()
	}

	return Recorded[K, S]{Key: key, Skill: skill, Known: known}
}

// priors returns the recorded state of every key in order, or
// ErrDuplicateKey when a key repeats.
func (t *Table[K, S]) priors(keys []K) (Snapshot[K, S], error) {
	prior := make(Snapshot[K, S], 0, len(keys))

	seen := make(map[K]struct{}, len(keys))
	for _, key := range keys {
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("%w: %v", ErrDuplicateKey, key)
		}

		seen[key] = struct{}{}
		prior = append(prior, t.prior(key))
	}

	return prior, nil
}

// apply stores the posterior skills, one per key in the same order.
func (t *Table[K, S]) apply(keys []K, posterior []S) {
	for i, key := range keys {
		t.store(key, posterior[i])
	}
}

// store saves a competitor's skill, registering the key on first sight.
func (t *Table[K, S]) store(key K, skill S) {
	if _, ok := t.skills[key]; !ok {
		t.keys = append(t.keys, key)
	}

	t.skills[key] = skill
}

// forget removes a competitor's skill while keeping its place in the key order.
func (t *Table[K, S]) forget(key K) {
	delete(t.skills, key)
}

// byDescendingScore sorts standings by descending Score, keeping the order
// of equal scores.
func byDescendingScore[K comparable, S Skill](standings []Standing[K, S]) {
	sort.SliceStable(standings, func(i, j int) bool {
		return standings[i].Skill.Score() > standings[j].Skill.Score()
	})
}

// flattenKeys concatenates the keys of every team in order.
func flattenKeys[K comparable](teams [][]K) []K {
	keys := make([]K, 0)
	for _, team := range teams {
		keys = append(keys, team...)
	}

	return keys
}

// flattenRecorded returns the skills of a snapshot in order.
func flattenRecorded[K comparable, S Skill](snapshot Snapshot[K, S]) []S {
	skills := make([]S, 0, len(snapshot))
	for _, recorded := range snapshot {
		skills = append(skills, recorded.Skill)
	}

	return skills
}

// flattenSkills concatenates the skills of every team in order.
func flattenSkills[S Skill](teams [][]S) []S {
	skills := make([]S, 0)
	for _, team := range teams {
		skills = append(skills, team...)
	}

	return skills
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

// resultCountError wraps ErrResultCount with the counts that disagree.
func resultCountError(want, got int) error {
	return fmt.Errorf("%w: got %d, want %d", ErrResultCount, got, want)
}

// checkTeamResultCount reports whether posterior holds one skill team per
// team and one skill per member, wrapping ErrResultCount when it does not.
func checkTeamResultCount[K comparable, S Skill](posterior [][]S, teams [][]K) error {
	if len(posterior) != len(teams) {
		return resultCountError(len(teams), len(posterior))
	}

	for i, team := range teams {
		if len(posterior[i]) != len(team) {
			return resultCountError(len(team), len(posterior[i]))
		}
	}

	return nil
}
