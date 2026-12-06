// This file holds the input validation of an OpenSkill system: options, skills and team shapes.

package openskill

import (
	"errors"
	"fmt"
	"math"

	"github.com/larsartmann/go-rating/rating"
)

// validate checks every configuration value of the system.
func (o *OpenSkill) validate() error {
	return errors.Join(
		checkNumber("mu", o.mu, false, false),
		checkNumber("sigma", o.sigma, true, false),
		checkNumber("beta", o.beta, true, false),
		checkNumber("tau", o.tau, false, false),
		checkNumber("kappa", o.kappa, false, true),
	)
}

// checkNumber requires a finite value, optionally positive, optionally below one.
func checkNumber(name string, value float64, positive, belowOne bool) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || (positive && value <= 0) || (!positive && value < 0) ||
		(belowOne && value >= 1) {
		return fmt.Errorf("%w: %s %v", ErrInvalidOption, name, value)
	}

	return nil
}

// checkSkill requires a finite mean and a finite positive sigma.
func checkSkill(skill Skill) error {
	switch {
	case math.IsNaN(skill.Mu) || math.IsInf(skill.Mu, 0) || math.IsNaN(skill.Sigma) || math.IsInf(skill.Sigma, 0):
		return fmt.Errorf("%w: mu %v sigma %v", rating.ErrNonFiniteSkill, skill.Mu, skill.Sigma)
	case skill.Sigma <= 0:
		return fmt.Errorf("%w: sigma %v", ErrInvalidOption, skill.Sigma)
	}

	return nil
}

// checkTeams requires at least two non-empty teams of valid skills and a match, empty when nil, that fits them.
func checkTeams(teams [][]Skill, m *rating.Match) error {
	members := make([]int, len(teams))
	for i, team := range teams {
		if len(team) == 0 {
			return fmt.Errorf("%w: team %d is empty", rating.ErrUnsupported, i)
		}

		members[i] = len(team)
		for _, skill := range team {
			if err := checkSkill(skill); err != nil {
				return err
			}
		}
	}

	if m == nil {
		m = &rating.Match{}
	}

	if err := rating.CheckMatch(members, *m); err != nil {
		return fmt.Errorf("openskill: the match does not fit %d teams: %w", len(teams), err)
	}

	return nil
}
