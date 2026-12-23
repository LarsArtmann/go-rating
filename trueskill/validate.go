// This file holds the validation of a TrueSkill system: its settings, and the teams, skills and weights of the matches it is asked to rate.

package trueskill

import (
	"fmt"

	"github.com/larsartmann/go-rating/internal/duel"
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// check rejects a system that is nil or the zero value, which no constructor
// built, wrapping ErrInvalidOption. Every method that can return an error
// starts from it, and a nil pointer is treated as the zero value.
func (t *TrueSkill) check() error {
	return duel.CheckSystem(t.orZero(), ErrInvalidOption)
}

// orZero returns the system itself, or the zero value of a system when t is
// nil, so that every method reads a nil pointer as the zero value.
func (t *TrueSkill) orZero() *TrueSkill {
	if t == nil {
		return new(TrueSkill)
	}

	return t
}

// checkTeams validates the match shape, every prior skill and weight.
func (t *TrueSkill) checkTeams(teams [][]Skill, m rating.Match) error {
	if len(teams) < leastTeams {
		return errorcontext.Of(rating.ErrTooFewSides, "the match has %s, it needs at least two",
			errorcontext.Count(len(teams), "team"))
	}

	members := make([]int, len(teams))
	for i, team := range teams {
		if len(team) == 0 {
			return errorcontext.Of(rating.ErrUnsupported, "team %d is empty, but every team needs a member", i)
		}

		members[i] = len(team)
	}

	if err := rating.CheckMatch(members, m); err != nil {
		return err
	}

	if err := checkSkills(teams); err != nil {
		return err
	}

	return checkWeights(m.Weights)
}

// checkSkill rejects a skill whose mean or deviation is not finite and, after
// that, a deviation that is not positive, naming the skill at place, for
// example "member 0 of team 1"; both wrap rating.ErrInvalidSkill.
func checkSkill(skill Skill, place string) error {
	if !mathx.Finite(skill.Mu) || !mathx.Finite(skill.Sigma) {
		return errorcontext.Of(rating.ErrInvalidSkill,
			"%s has mean %v and deviation %v, they must be finite", place, skill.Mu, skill.Sigma)
	}

	if !(skill.Sigma > 0) {
		return errorcontext.Of(rating.ErrInvalidSkill,
			"%s has deviation %v, it must be finite and positive", place, skill.Sigma)
	}

	return nil
}

// checkSkills checks every prior of the teams through checkSkill.
func checkSkills(teams [][]Skill) error {
	for i, team := range teams {
		for member, skill := range team {
			if err := checkSkill(skill, fmt.Sprintf("member %d of team %d", member, i)); err != nil {
				return err
			}
		}
	}

	return nil
}

// checkCompetitors checks the competitors of an expected score through
// checkSkill, as checkSkills checks the members of the teams.
func checkCompetitors(skills []Skill) error {
	for i, skill := range skills {
		if err := checkSkill(skill, fmt.Sprintf("competitor %d", i)); err != nil {
			return err
		}
	}

	return nil
}

// checkWeights rejects a participation weight above 1, which would let a
// member play more than fully; rating.CheckMatch rejects the other weights.
func checkWeights(weights [][]float64) error {
	for i, side := range weights {
		for j, weight := range side {
			if weight > fullParticipation {
				return errorcontext.Of(rating.ErrInvalidWeight,
					"member %d of team %d has weight %v, it must not exceed 1", j, i, weight)
			}
		}
	}

	return nil
}

// validate checks the settings of t and names the first value out of range.
func (t *TrueSkill) validate() error {
	if !mathx.Finite(t.mu) {
		return errorcontext.Of(ErrInvalidOption, "mu is %v, it must be finite", t.mu)
	}

	if !mathx.Finite(t.sigma) || !(t.sigma > 0) {
		return errorcontext.Of(ErrInvalidOption, "sigma is %v, it must be finite and positive", t.sigma)
	}

	if !mathx.Finite(t.beta) || !(t.beta > 0) {
		return errorcontext.Of(ErrInvalidOption, "beta is %v, it must be finite and positive", t.beta)
	}

	if !mathx.Finite(t.tau) || t.tau < 0 {
		return errorcontext.Of(ErrInvalidOption, "tau is %v, it must be finite and non-negative", t.tau)
	}

	if !mathx.Finite(t.drawProbability) || !(t.drawProbability >= 0) || t.drawProbability >= certainDraw {
		return errorcontext.Of(ErrInvalidOption,
			"draw probability is %v, it must be at least 0 and below 1", t.drawProbability)
	}

	return nil
}
