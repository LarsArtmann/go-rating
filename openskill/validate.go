// This file holds the input validation of an OpenSkill system: options, skills and team shapes.

package openskill

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// validate checks every configuration value of the system and reports each
// one that is out of range in one error wrapping ErrInvalidOption.
func (o *OpenSkill) validate() error {
	problems := []string{
		nonNegativeProblem("mu", o.mu),
		positiveProblem("sigma", o.sigma),
		positiveProblem("beta", o.beta),
		nonNegativeProblem("tau", o.tau),
		belowOneProblem("kappa", o.kappa),
		nonNegativeProblem("epsilon", o.epsilon),
		atLeastOneProblem("window", o.window),
	}
	problems = slices.DeleteFunc(problems, func(problem string) bool { return problem == "" })

	if len(problems) > 0 {
		return errorcontext.Of(ErrInvalidOption, "%s", strings.Join(problems, "; "))
	}

	return nil
}

// configure applies the options to the system in order, none of which may be
// nil, and validates the result. The error of an option is returned as it
// is; a nil option or a value out of range is an error wrapping
// ErrInvalidOption.
func (o *OpenSkill) configure(options []Option) error {
	for position, option := range options {
		if option == nil {
			return errorcontext.NilOption(ErrInvalidOption, position)
		}

		if err := option(o); err != nil {
			return err
		}
	}

	return o.validate()
}

// check rejects a system that no constructor built: the zero value, which has
// no model, and a nil pointer, which every method treats as the zero value.
func (o *OpenSkill) check() error {
	if o == nil || o.model == nil {
		return errorcontext.Of(ErrInvalidOption, "the system is the zero value, build it with New or Default")
	}

	return nil
}

// checkMatch rejects the zero value of a system and teams that are not valid
// or do not fit the match; a nil match is not checked.
func (o *OpenSkill) checkMatch(teams [][]Skill, m *rating.Match) error {
	if err := o.check(); err != nil {
		return err
	}

	return checkTeams(teams, m)
}

// finiteProblem returns what is wrong with a setting that is not finite, or
// an empty string when it is.
func finiteProblem(name string, value float64) string {
	if !mathx.Finite(value) {
		return fmt.Sprintf("%s is %v, it must be finite", name, value)
	}

	return ""
}

// nonNegativeProblem returns what is wrong with a setting that must be
// finite and not negative, or an empty string when it is valid.
func nonNegativeProblem(name string, value float64) string {
	if problem := finiteProblem(name, value); problem != "" {
		return problem
	}

	if value < 0 {
		return fmt.Sprintf("%s is %v, it must not be negative", name, value)
	}

	return ""
}

// positiveProblem returns what is wrong with a setting that must be finite
// and positive, or an empty string when it is valid.
func positiveProblem(name string, value float64) string {
	if problem := finiteProblem(name, value); problem != "" {
		return problem
	}

	if value <= 0 {
		return fmt.Sprintf("%s is %v, it must be positive", name, value)
	}

	return ""
}

// belowOneProblem returns what is wrong with a setting that must be finite,
// not negative and below 1, or an empty string when it is valid.
func belowOneProblem(name string, value float64) string {
	if problem := nonNegativeProblem(name, value); problem != "" {
		return problem
	}

	if value >= 1 {
		return fmt.Sprintf("%s is %v, it must be below 1", name, value)
	}

	return ""
}

// atLeastOneProblem returns what is wrong with a whole-number setting that
// must be at least 1, or an empty string when it is valid.
func atLeastOneProblem(name string, value int) string {
	if value < 1 {
		return fmt.Sprintf("%s is %d, it must be at least 1", name, value)
	}

	return ""
}

// checkSkill requires a finite mean and a finite positive sigma.
func checkSkill(skill Skill) error {
	switch {
	case !mathx.Finite(skill.Mu) || !mathx.Finite(skill.Sigma):
		return errorcontext.Of(rating.ErrInvalidSkill, "mu is %v and sigma is %v, they must be finite",
			skill.Mu, skill.Sigma)
	case skill.Sigma <= 0:
		return errorcontext.Of(rating.ErrInvalidSkill, "sigma is %v, it must be positive", skill.Sigma)
	}

	return nil
}

// checkPosterior rejects a skill the update produced that no system can use:
// a mean or deviation that is not finite, or a deviation that is not positive.
// Such a skill means the update overflowed, so the error wraps ErrOverflow.
func checkPosterior(team, member int, skill Skill) error {
	if !mathx.Finite(skill.Mu) || !mathx.Finite(skill.Sigma) || skill.Sigma <= 0 {
		return errorcontext.Of(ErrOverflow, "team %d member %d came out as mu %v and sigma %v, "+
			"but mu must be finite and sigma finite and positive", team, member, skill.Mu, skill.Sigma)
	}

	return nil
}

// checkTeams requires at least two non-empty teams of valid skills and a match, empty when nil, that fits them.
func checkTeams(teams [][]Skill, m *rating.Match) error {
	members := make([]int, len(teams))
	for i, team := range teams {
		if len(team) == 0 {
			return errorcontext.Of(rating.ErrUnsupported, "team %d is empty, but every team needs a member", i)
		}

		members[i] = len(team)
		for member, skill := range team {
			if err := checkSkill(skill); err != nil {
				return errorcontext.In(err, "team %d member %d", i, member)
			}
		}
	}

	if m == nil {
		m = &rating.Match{}
	}

	return rating.CheckMatch(members, *m)
}
