package rating

import (
	errorfamily "github.com/larsartmann/go-error-family"
)

// Sentinel errors of the package. Every sentinel is a coded error whose code
// names its package and its condition; a call site adds where the problem sits
// with errorcontext.Of. A Rejection says the data handed to the library is
// unacceptable and nothing changed. An Orchestration error says the calling
// program or a System broke the contract of the package, which is a bug in
// that program or system and not in the data.
var (
	// ErrTooFewSides is returned when a match has fewer than two sides.
	ErrTooFewSides error = errorfamily.NewRejection("rating.too_few_sides", "a match needs at least two sides")
	// ErrRankCount is returned when Ranks does not have one entry per side.
	ErrRankCount error = errorfamily.NewRejection("rating.rank_count", "ranks need one entry per side")
	// ErrNegativeRank is returned when a rank is below zero.
	ErrNegativeRank error = errorfamily.NewRejection("rating.negative_rank", "ranks cannot be negative")
	// ErrWeightCount is returned when Weights does not match the side member counts.
	ErrWeightCount error = errorfamily.NewRejection("rating.weight_count", "weights need one entry per side member")
	// ErrInvalidWeight is returned when a weight is negative or not finite.
	ErrInvalidWeight error = errorfamily.NewRejection(
		"rating.invalid_weight",
		"weights must be finite and non-negative",
	)
	// ErrInvalidSkill is returned when a skill holds a value its system cannot
	// rate with: a number that is not finite, or an uncertainty that is not positive.
	ErrInvalidSkill error = errorfamily.NewRejection(
		"rating.invalid_skill",
		"a skill holds a value its system cannot use",
	)
	// ErrUnsupported is returned when a system cannot rate or predict a kind of match.
	ErrUnsupported error = errorfamily.NewRejection("rating.unsupported", "this system does not support that match")
	// ErrSkillType is returned when an erased skill is nil, a nil pointer of
	// the concrete skill type, or of another type than the one the wrapped
	// system rates with.
	ErrSkillType error = errorfamily.NewOrchestration("rating.skill_type", "skill type does not match the system")
	// ErrNilSystem is returned by Rate of Pairwise and Erase, by RateSingles and
	// by the methods of a Table that rate, when the wrapped system, team system
	// or duel is nil or a nil pointer, which no constructor of its package built.
	// A method without an error answers the zero value.
	ErrNilSystem error = errorfamily.NewOrchestration("rating.nil_system", "a system adapter holds no system")
	// ErrDuplicateKey is returned when the same competitor appears on two sides
	// of one match.
	ErrDuplicateKey error = errorfamily.NewRejection("rating.duplicate_key", "a competitor cannot appear on two sides")
	// ErrInvalidKey is returned by Set, Record and RecordTeams when a competitor
	// key does not compare equal to itself, such as a NaN float: no table can
	// find such a key again. Nothing is stored.
	ErrInvalidKey error = errorfamily.NewRejection(
		"rating.invalid_key",
		"a competitor key does not compare equal to itself",
	)
	// ErrNotTeamSystem is returned by RecordTeams when the table's system does
	// not implement TeamSystem, which the calling program can know beforehand.
	ErrNotTeamSystem error = errorfamily.NewOrchestration("rating.not_team_system", "the system does not rate teams")
	// ErrResultCount is returned when a system returns a different number of
	// skills than the match has sides, a different number of teams than the
	// match has, or a team result with a different number of skills than the
	// team has members.
	ErrResultCount error = errorfamily.NewOrchestration(
		"rating.result_count",
		"the system returned a different number of skills",
	)
)
