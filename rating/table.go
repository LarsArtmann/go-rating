package rating

import (
	"sort"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// Recorded is one competitor's state as it was before a match was recorded.
type Recorded[K comparable, S Skill] struct {
	// Key identifies the competitor.
	Key K `json:"key"`
	// Skill is the competitor's skill before the match.
	Skill S `json:"skill"`
	// Known reports whether the competitor already had a skill; if not, Skill
	// is the system's newcomer skill.
	Known bool `json:"known"`
}

// Snapshot is the prior state of every competitor of a match, in side order.
type Snapshot[K comparable, S Skill] []Recorded[K, S]

// Standing is one known competitor and the skill it is ranked on.
type Standing[K comparable, S Skill] struct {
	// Key identifies the competitor.
	Key K `json:"key"`
	// Skill is the competitor's current skill.
	Skill S `json:"skill"`
}

// Table holds the current skill of every competitor and applies matches to
// it with its system. A Table is not safe for concurrent use. The zero value
// of Table is ready as well, but rates with no system: Record and
// RecordTeams return an error wrapping ErrNilSystem and an unknown competitor
// has the zero skill, while Set, Restore and Standings work as on any table.
// Only the nil pointer panics, on the first method call.
type Table[K comparable, S Skill] struct {
	system System[S]
	// entries holds one entry per competitor ever seen, in first-seen
	// order; positions is the index of a competitor's entry; knownCount
	// counts the entries that hold a stored skill.
	entries    []entry[K, S]
	positions  map[K]int
	knownCount int
}

// entry is one competitor's place in a Table: its key, its stored skill and
// whether the skill is stored. A place outlives being forgotten: Restore
// keeps it, so a competitor that is recorded again keeps the position of its
// first sight among equal scores.
type entry[K comparable, S Skill] struct {
	key   K
	skill S
	known bool
}

// NewTable returns an empty Table that rates with system. A system that is
// nil or a nil pointer is accepted: Record and RecordTeams then return an
// error wrapping ErrNilSystem, and Skill answers the zero skill for an
// unknown competitor.
func NewTable[K comparable, S Skill](system System[S]) *Table[K, S] {
	return &Table[K, S]{
		system:     system,
		entries:    nil,
		positions:  make(map[K]int),
		knownCount: 0,
	}
}

// Skill returns the stored skill of the competitor, or the newcomer skill
// when the competitor is unknown; when the table rates with no system, an
// unknown competitor gets the zero skill.
func (t *Table[K, S]) Skill(key K) S {
	if skill, ok := t.stored(key); ok {
		return skill
	}

	return t.newcomer()
}

// newcomer returns the skill the system gives a competitor with no history,
// or the zero skill when the table rates with no system.
func (t *Table[K, S]) newcomer() S {
	if nilSystem(t.system) {
		var zero S

		return zero
	}

	return t.system.Newcomer()
}

// Known reports whether the competitor has a stored skill.
func (t *Table[K, S]) Known(key K) bool {
	_, ok := t.stored(key)

	return ok
}

// Len returns the number of known competitors.
func (t *Table[K, S]) Len() int {
	return t.knownCount
}

// stored returns the stored skill of the key, or false when the competitor
// is unknown: never seen, or forgotten by Restore.
func (t *Table[K, S]) stored(key K) (S, bool) {
	position, seen := t.positions[key]
	if !seen || !t.entries[position].known {
		var zero S

		return zero, false
	}

	return t.entries[position].skill, true
}

// check reports whether the table rates with no system: a nil system, or a
// nil pointer stored in one, which no constructor built.
func (t *Table[K, S]) check() error {
	if nilSystem(t.system) {
		return errorcontext.Of(ErrNilSystem,
			"the system of the table is nil, it must be a system built by its package, such as Default()")
	}

	return nil
}

// Record applies m, a match with one competitor per side in keys order, and
// returns the competitors' prior state. A table that rates with no system
// returns an error wrapping ErrNilSystem before the keys are looked at. A
// key that does not compare equal to itself, such as a NaN float, returns an
// error wrapping ErrInvalidKey, and a key that appears twice returns one
// wrapping ErrDuplicateKey; the table is unchanged in both cases. When the
// system rejects the match the table is unchanged and the snapshot is nil. It
// returns ErrResultCount when the system returns a different number of skills
// than there are sides; the table is then unchanged and the snapshot is nil
// as well.
func (t *Table[K, S]) Record(keys []K, m Match) (Snapshot[K, S], error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	prior, err := t.priors(keys)
	if err != nil {
		return nil, err
	}

	skills := flattenRecorded(prior)

	posterior, err := t.system.Rate(skills, m)
	if err != nil {
		return nil, err
	}

	if len(posterior) != len(keys) {
		return nil, resultCountError("skill", len(keys), len(posterior))
	}

	t.apply(keys, posterior)

	return prior, nil
}

// Restore writes every recorded skill back and forgets the competitors whose
// Known is false; it undoes the Record or RecordTeams call that produced
// the snapshot. Only the latest snapshot undoes a recording: an older one
// restores what it saw and leaves every later posterior as it is, although
// that posterior was computed from the skill the snapshot puts back. A
// forgotten competitor keeps its place in the first-seen order: recorded
// again, it ranks at that place among equal scores.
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
// scores keep the order in which the competitors were first seen, a
// competitor that Restore forgot included: it keeps the place of its first
// sight when it is recorded again.
func (t *Table[K, S]) Standings() []Standing[K, S] {
	standings := make([]Standing[K, S], 0, t.knownCount)
	for _, place := range t.entries {
		if place.known {
			standings = append(standings, Standing[K, S]{Key: place.key, Skill: place.skill})
		}
	}

	byDescendingScore(standings)

	return standings
}

// prior returns the recorded state of one competitor.
func (t *Table[K, S]) prior(key K) Recorded[K, S] {
	skill, known := t.stored(key)
	if !known {
		skill = t.newcomer()
	}

	return Recorded[K, S]{Key: key, Skill: skill, Known: known}
}

// priors returns the recorded state of every key in order, or an error
// wrapping ErrInvalidKey for a key that no table can find again and
// ErrDuplicateKey when a key repeats.
func (t *Table[K, S]) priors(keys []K) (Snapshot[K, S], error) {
	if err := checkSideKeys(keys); err != nil {
		return nil, err
	}

	prior := make(Snapshot[K, S], 0, len(keys))

	seen := make(map[K]struct{}, len(keys))
	for _, key := range keys {
		if _, dup := seen[key]; dup {
			return nil, errorcontext.Of(ErrDuplicateKey,
				"competitor %v is on two sides of the match, but a competitor can be on only one", key)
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

// store saves a competitor's skill, creating its entry on first sight; the
// zero value of Table gets its positions on the first store.
func (t *Table[K, S]) store(key K, skill S) {
	if t.positions == nil {
		t.positions = make(map[K]int)
	}

	position, seen := t.positions[key]
	if !seen {
		position = len(t.entries)
		t.positions[key] = position
		t.entries = append(t.entries, entry[K, S]{key: key, skill: skill, known: false})
	}

	if !t.entries[position].known {
		t.knownCount++
	}

	t.entries[position].skill, t.entries[position].known = skill, true
}

// forget drops a competitor's stored skill while keeping its entry, and so
// its place in the first-seen order.
func (t *Table[K, S]) forget(key K) {
	position, seen := t.positions[key]
	if !seen || !t.entries[position].known {
		return
	}

	var zero S

	t.entries[position].skill, t.entries[position].known = zero, false
	t.knownCount--
}

// byDescendingScore sorts standings by descending Score, keeping the order
// of equal scores.
func byDescendingScore[K comparable, S Skill](standings []Standing[K, S]) {
	sort.SliceStable(standings, func(i, j int) bool {
		return standings[i].Skill.Score() > standings[j].Skill.Score()
	})
}

// flattenRecorded returns the skills of a snapshot in order.
func flattenRecorded[K comparable, S Skill](snapshot Snapshot[K, S]) []S {
	skills := make([]S, 0, len(snapshot))
	for _, recorded := range snapshot {
		skills = append(skills, recorded.Skill)
	}

	return skills
}
