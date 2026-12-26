package rating

import (
	"reflect"
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	matchranks "github.com/larsartmann/go-rating/internal/ranks"
)

// membersPerSide is the number of competitors on one side of a pairwise match.
const membersPerSide = 1

// fullParticipation is the weight of a member who plays the whole match; a
// pairwise duel has no notion of partial play, so it is the only accepted weight.
const fullParticipation = 1.0

// Pairwise turns a two-sided Duel into a System for matches with any number of
// sides: it replays the match as one duel per ordered pair of sides in rank
// order, an earlier side wins against a lower-ranked side and equal ranks draw,
// and each side's skill carries forward from one duel to the next. In every
// duel the side with the lower input index is the first argument, so it is the
// home side of a duel system with a home advantage. Every side
// has one member and only full participation is supported. A duel that is nil
// or a nil pointer is no system: Rate rejects it with an error wrapping
// ErrNilSystem before it looks at the match, and Newcomer answers with the
// zero skill.
func Pairwise[S Skill](duel Duel[S]) System[S] {
	return pairwise[S]{duel: duel}
}

// pairwise rates many-sided matches by splitting them into duels.
type pairwise[S Skill] struct {
	duel Duel[S]
}

// Newcomer returns the underlying duel system's skill for a competitor with
// no history, or the zero value of S when the duel is nil or a nil pointer.
func (p pairwise[S]) Newcomer() S {
	if nilSystem(p.duel) {
		var zero S

		return zero
	}

	return p.duel.Newcomer()
}

// Rate returns the posterior skills after the sides with the given prior
// skills finished the match described by m; the inputs are never modified and
// the results keep the input order. A duel that is nil or a nil pointer is an
// error wrapping ErrNilSystem, returned before the match is looked at. A
// rejected match returns a nil slice and one of this package's errors.
func (p pairwise[S]) Rate(skills []S, m Match) ([]S, error) {
	if nilSystem(p.duel) {
		return nil, errorcontext.Of(ErrNilSystem,
			"the duel of the pairwise system is nil, it must be a system built by its package, such as Default()")
	}

	if err := p.check(skills, m); err != nil {
		return nil, err
	}

	states := slices.Clone(skills)

	ranks := m.Ranks
	if ranks == nil { // nil ranks mean the input order is the finishing order
		ranks = matchranks.InputRanks(len(states))
	}

	order := matchranks.RankOrder(ranks)
	if err := p.playAll(states, order, ranks); err != nil {
		return nil, err
	}

	return states, nil
}

// check validates m for one member per side and rejects every weight that is
// not full participation, because a pairwise duel cannot express partial play.
func (p pairwise[S]) check(skills []S, m Match) error {
	members := make([]int, len(skills))
	for side := range members {
		members[side] = membersPerSide
	}

	if err := CheckMatch(members, m); err != nil {
		return err
	}

	for side, sideWeights := range m.Weights {
		for member, w := range sideWeights {
			if w != fullParticipation {
				return errorcontext.Of(ErrUnsupported,
					"side %d member %d has weight %v, but a pairwise duel rates only a weight of 1", side, member, w)
			}
		}
	}

	return nil
}

// playAll runs one duel for every pair of sides in finishing order, earlier
// against later, writing both posterior skills back before the next pair so a
// side's skill carries forward from one duel to the next. Each duel is asked
// with the side of the lower input index first, the home side of a duel system
// that knows one, and with the outcome seen from that side.
func (p pairwise[S]) playAll(states []S, order, ranks []int) error {
	for pos, earlier := range order {
		for _, later := range order[pos+1:] {
			first, second := min(earlier, later), max(earlier, later)
			outcome := outcomeOf(ranks[first], ranks[second])

			a, b, err := p.duel.Duel(states[first], states[second], outcome)
			if err != nil {
				return errorcontext.In(err, "the duel between sides %d and %d", earlier, later)
			}

			states[first], states[second] = a, b
		}
	}

	return nil
}

// outcomeOf returns the result of the duel between the sides of rank firstRank
// and secondRank, seen from the first side: a better rank wins, a worse rank
// loses and equal ranks draw.
func outcomeOf(firstRank, secondRank int) Outcome {
	switch {
	case firstRank < secondRank:
		return Win
	case firstRank > secondRank:
		return Loss
	default:
		return Draw
	}
}

// nilSystem reports whether system holds no system: a nil interface, or a nil
// pointer, map, slice, channel or function stored in one, which no constructor
// built and which panics in the first method that reads it. Every adapter of
// the package asks it before it uses the system it holds.
func nilSystem(system any) bool {
	if system == nil {
		return true
	}

	value := reflect.ValueOf(system)
	kind := value.Kind()
	nilable := kind == reflect.Chan || kind == reflect.Func || kind == reflect.Map ||
		kind == reflect.Pointer || kind == reflect.Slice

	return nilable && value.IsNil()
}
