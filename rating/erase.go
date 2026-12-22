package rating

import (
	"reflect"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// Any is a System whose skill type is erased to Skill, for applications that
// choose the rating system at runtime from configuration and therefore cannot
// name the skill type at compile time.
type Any = System[Skill]

// Erase wraps a typed system so it can be used through Any, which hides the
// system's concrete skill type behind the Skill interface. Rate rejects nil
// skills, nil pointers of the concrete skill type and wrongly typed skills
// with an error wrapping ErrSkillType before the wrapped system runs, so a
// wrong type never yields a partial result. A system that is nil or a nil
// pointer is no system: Rate rejects it with an error wrapping ErrNilSystem
// before the skills are checked, and Newcomer answers nil.
//
//nolint:ireturn // hiding the concrete skill type behind Any is the purpose of this seam
func Erase[S Skill](system System[S]) Any {
	return erasedSystem[S]{system}
}

// erasedSystem adapts a System[S] to the type-erased Any interface.
type erasedSystem[S Skill] struct {
	system System[S]
}

// Newcomer returns the wrapped system's newcomer skill as a Skill, or nil
// when the wrapped system is nil or a nil pointer.
//
//nolint:ireturn // the erased system hides its concrete skill type, so the newcomer can only surface as Skill
func (e erasedSystem[S]) Newcomer() Skill {
	if nilSystem(e.system) {
		return nil
	}

	return e.system.Newcomer()
}

// Rate checks every element of skills, then rates through the wrapped system.
// A wrapped system that is nil or a nil pointer is an error wrapping
// ErrNilSystem, returned before the skills are checked. The first nil, nil
// pointer or wrongly typed element produces an error wrapping ErrSkillType
// that names the position and its dynamic type; no system call happens in
// that case.
func (e erasedSystem[S]) Rate(skills []Skill, m Match) ([]Skill, error) {
	if nilSystem(e.system) {
		return nil, errorcontext.Of(ErrNilSystem,
			"the system of the erased system is nil, it must be a system built by its package, such as Default()")
	}

	typed := make([]S, len(skills))
	for pos, skill := range skills {
		concrete, ok := skill.(S)
		if skill == nil || !ok || nilSkill(skill) {
			return nil, errorcontext.Of(ErrSkillType,
				"position %d holds %T, it must hold a skill of the wrapped system's type", pos, skill)
		}

		typed[pos] = concrete
	}

	posterior, err := e.system.Rate(typed, m)
	if err != nil {
		return nil, err
	}

	result := make([]Skill, len(posterior))
	for pos, s := range posterior {
		result[pos] = s
	}

	return result, nil
}

// nilSkill reports whether skill is a nil pointer of a pointer skill type. It
// passes the assertion to S, but the wrapped system reads a field of it and
// panics, so it is no skill the system can rate with.
func nilSkill(skill Skill) bool {
	value := reflect.ValueOf(skill)

	return value.Kind() == reflect.Pointer && value.IsNil()
}
