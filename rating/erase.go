package rating

import (
	"errors"
	"fmt"
)

// Any is a System whose skill type is erased to Skill, for applications that
// choose the rating system at runtime from configuration and therefore cannot
// name the skill type at compile time.
type Any = System[Skill]

// ErrSkillType is returned when an erased skill is nil or not of the concrete
// skill type the wrapped system rates with.
var ErrSkillType = errors.New("rating: skill type does not match the system")

// Erase wraps a typed system so it can be used through Any, which hides the
// system's concrete skill type behind the Skill interface. Rate rejects nil
// or wrongly typed skills with an error wrapping ErrSkillType before the
// wrapped system runs, so a wrong type never yields a partial result.
//
//nolint:ireturn // hiding the concrete skill type behind Any is the purpose of this seam
func Erase[S Skill](system System[S]) Any {
	return erasedSystem[S]{system}
}

// erasedSystem adapts a System[S] to the type-erased Any interface.
type erasedSystem[S Skill] struct {
	system System[S]
}

// Newcomer returns the wrapped system's newcomer skill as a Skill.
//
//nolint:ireturn // the erased system hides its concrete skill type, so the newcomer can only surface as Skill
func (e erasedSystem[S]) Newcomer() Skill {
	return e.system.Newcomer()
}

// Rate checks every element of skills, then rates through the wrapped system.
// The first nil or wrongly typed element produces an error wrapping
// ErrSkillType that names the position and its dynamic type; no system call
// happens in that case.
func (e erasedSystem[S]) Rate(skills []Skill, m Match) ([]Skill, error) {
	typed := make([]S, len(skills))
	for pos, skill := range skills {
		s, ok := skill.(S)
		if skill == nil || !ok {
			return nil, fmt.Errorf("%w: position %d has type %T", ErrSkillType, pos, skill)
		}

		typed[pos] = s
	}

	posterior, err := e.system.Rate(typed, m)
	if err != nil {
		return nil, fmt.Errorf("the wrapped system did not rate the match: %w", err)
	}

	result := make([]Skill, len(posterior))
	for pos, s := range posterior {
		result[pos] = s
	}

	return result, nil
}
