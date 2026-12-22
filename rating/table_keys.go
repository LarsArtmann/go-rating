// This file holds what a Table needs from a competitor key: Set stores a
// skill under one directly, and the checks reject a key that no table can
// find again, before anything changes in the table.

package rating

import (
	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// Set stores the skill of a competitor and marks it as known. The key must
// compare equal to itself, as a NaN float does not: a key no table can find
// again gets an error wrapping ErrInvalidKey, and nothing is stored.
func (t *Table[K, S]) Set(key K, skill S) error {
	if !findsItself(key) {
		return errorcontext.Of(ErrInvalidKey,
			"the key %v does not compare equal to itself, so no table can find it again", key)
	}

	t.store(key, skill)

	return nil
}

// findsItself reports whether key compares equal to itself, which every key of
// a Table must: a value such as a NaN float never matches in a lookup, so the
// table could store it but never find it again. The lookup in a map of one
// entry answers it the way the table's own map would.
func findsItself[K comparable](key K) bool {
	_, ok := map[K]struct{}{key: {}}[key]

	return ok
}

// checkSideKeys rejects a key of a match with one competitor per side that no
// table can find again, naming its side.
func checkSideKeys[K comparable](keys []K) error {
	for side, key := range keys {
		if !findsItself(key) {
			return errorcontext.Of(ErrInvalidKey,
				"the key of side %d does not compare equal to itself, so no table can find it again", side)
		}
	}

	return nil
}

// checkTeamKeys rejects a key of a team match that no table can find again,
// naming its team and its place in the team.
func checkTeamKeys[K comparable](teams [][]K) error {
	for team, members := range teams {
		for member, key := range members {
			if !findsItself(key) {
				return errorcontext.Of(ErrInvalidKey,
					"the key of team %d member %d does not compare equal to itself, so no table can find it again",
					team, member)
			}
		}
	}

	return nil
}
