// Package fit holds what the iterative maximum-likelihood fits of the batch
// models share: the settings of a fit, the iteration that repeats an update
// until the worths settle, and the conversion of worths to abilities.
package fit

import (
	"math"
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// Defaults of every fit.
const (
	// StartWorth is the worth every competitor starts the iteration at.
	StartWorth = 1.0
	// DefaultTolerance is the largest relative worth change still called converged.
	DefaultTolerance = 1e-10
	// DefaultMaxIterations is the number of updates a fit runs at most.
	DefaultMaxIterations = 1000
)

// Settings holds what the options of a fit configure.
type Settings struct {
	Tolerance     float64 // largest relative worth change still called converged
	MaxIterations int     // updates the iteration runs at most
}

// Default returns the settings a fit runs with when no option changes them.
func Default() Settings {
	return Settings{Tolerance: DefaultTolerance, MaxIterations: DefaultMaxIterations}
}

// Tolerance sets the convergence tolerance.
func Tolerance(tol float64) func(*Settings) error {
	return func(s *Settings) error {
		s.Tolerance = tol

		return nil
	}
}

// MaxIterations sets the update limit.
func MaxIterations(n int) func(*Settings) error {
	return func(s *Settings) error {
		s.MaxIterations = n

		return nil
	}
}

// Configure returns the default settings changed by every option in order, or
// the first error an option or the validation reports. A nil option is
// rejected with an error that wraps invalid and names its position.
func Configure[Option ~func(*Settings) error](options []Option, invalid error) (Settings, error) {
	settings := Default()

	for position, option := range options {
		if option == nil {
			return Settings{}, errorcontext.NilOption(invalid, position)
		}

		if err := option(&settings); err != nil {
			return Settings{}, err
		}
	}

	if err := settings.Validate(invalid); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

// Validate rejects a tolerance that is not finite and inside the open interval
// from zero to one, or an update limit below one; the error wraps invalid.
func (s Settings) Validate(invalid error) error {
	if !mathx.Finite(s.Tolerance) || s.Tolerance <= 0 || s.Tolerance >= 1 {
		return errorcontext.Of(invalid, "tolerance is %v, it must be finite and between 0 and 1", s.Tolerance)
	}

	if s.MaxIterations < 1 {
		return errorcontext.Of(invalid, "iteration limit is %d, it must be at least 1", s.MaxIterations)
	}

	return nil
}

// NoConvergence returns the error of a fit that ran every update with relative
// changes above the tolerance; it wraps cause.
func (s Settings) NoConvergence(cause error) error {
	return errorcontext.Of(cause, "the fit ran %s and the largest relative change is still above the tolerance %v, "+
		"but the change must end at or below it",
		errorcontext.Count(s.MaxIterations, "update"), s.Tolerance)
}

// Iterate starts every competitor at StartWorth and repeats step, which
// updates the worths in place and returns their largest relative change, until
// the change is at most the tolerance or the update limit is reached; it
// reports whether the worths settled.
func (s Settings) Iterate(competitors int, step func(worths []float64) float64) ([]float64, bool) {
	worths := slices.Repeat([]float64{StartWorth}, competitors)

	for range s.MaxIterations {
		if step(worths) <= s.Tolerance {
			return worths, true
		}
	}

	return worths, false
}

// Settle finishes one update: updated holds the new worth of every competitor.
// It copies them into worths and returns their largest relative change.
func Settle(updated, worths []float64) float64 {
	change := 0.0
	for i, worth := range worths {
		change = math.Max(change, math.Abs(updated[i]-worth)/worth)
	}

	copy(worths, updated)

	return change
}

// Abilities converts worths to abilities: natural logarithms shifted to sum to zero.
func Abilities(worths []float64) []float64 {
	logs, total := make([]float64, len(worths)), 0.0
	for i, worth := range worths {
		logs[i] = math.Log(worth)
		total += logs[i]
	}

	shift := total / float64(len(worths))
	for i := range logs {
		logs[i] -= shift
	}

	return logs
}

// InOrder returns the skill of every competitor, in the order the competitors
// are given; a competitor without a skill is rejected with an error that
// wraps missing.
func InOrder[K comparable, S rating.Skill](competitors []K, skills map[K]S, missing error) ([]S, error) {
	ordered := make([]S, len(competitors))
	for i, competitor := range competitors {
		skill, known := skills[competitor]
		if !known {
			return nil, errorcontext.Of(
				missing,
				"competitor %v has no skill, but every competitor of the dataset needs one",
				competitor,
			)
		}

		ordered[i] = skill
	}

	return ordered, nil
}

// Positions returns the position of every item, in the order given.
func Positions[K comparable](items []K) map[K]int {
	positions := make(map[K]int, len(items))
	for position, item := range items {
		positions[item] = position
	}

	return positions
}

// By maps every competitor to the skill that build makes of its ability.
func By[K comparable, S any](competitors []K, abilities []float64, build func(float64) S) map[K]S {
	skills := make(map[K]S, len(competitors))
	for i, competitor := range competitors {
		skills[competitor] = build(abilities[i])
	}

	return skills
}
