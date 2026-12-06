// This file holds the validation of a TrueSkill system: its settings, and the teams, skills and weights of the matches it is asked to rate.

package trueskill

import (
	"fmt"
	"math"

	"github.com/larsartmann/go-rating/rating"
)

// checkTeams validates the match shape, every prior skill and weight.
func (t *TrueSkill) checkTeams(teams [][]Skill, m rating.Match) error {
	if len(teams) < leastTeams {
		return fmt.Errorf("trueskill: %w: got %d teams", rating.ErrTooFewSides, len(teams))
	}

	members := make([]int, len(teams))
	for i, team := range teams {
		if len(team) == 0 {
			return fmt.Errorf("trueskill: %w: team %d is empty", rating.ErrUnsupported, i)
		}

		members[i] = len(team)
	}

	if err := rating.CheckMatch(members, m); err != nil {
		return fmt.Errorf("trueskill: %w", err)
	}

	if err := checkSkills(teams); err != nil {
		return err
	}

	return checkWeights(m.Weights)
}

// checkSkills checks every prior: a non-finite mean or deviation wraps
// rating.ErrNonFiniteSkill, a non-positive deviation ErrInvalidOption.
func checkSkills(teams [][]Skill) error {
	for i, team := range teams {
		for member, skill := range team {
			if !finite(skill.Mu) || !finite(skill.Sigma) {
				return fmt.Errorf("trueskill: member %d of team %d: %w: mean %v deviation %v",
					member, i, rating.ErrNonFiniteSkill, skill.Mu, skill.Sigma)
			}

			if !(skill.Sigma > 0) {
				return fmt.Errorf("trueskill: member %d of team %d has a deviation %v that is not positive: %w",
					member, i, skill.Sigma, ErrInvalidOption)
			}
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
				return fmt.Errorf(
					"trueskill: %w: member %d of team %d has weight %v: partial play cannot exceed full participation",
					rating.ErrInvalidWeight,
					j,
					i,
					weight,
				)
			}
		}
	}

	return nil
}

// validate checks the settings of t and names the first value out of range.
func (t *TrueSkill) validate() error {
	if !finite(t.mu) {
		return fmt.Errorf("trueskill: mu %v is not finite: %w", t.mu, ErrInvalidOption)
	}

	if !finite(t.sigma) || !(t.sigma > 0) {
		return fmt.Errorf("trueskill: sigma %v is not finite and positive: %w", t.sigma, ErrInvalidOption)
	}

	if !finite(t.beta) || !(t.beta > 0) {
		return fmt.Errorf("trueskill: beta %v is not finite and positive: %w", t.beta, ErrInvalidOption)
	}

	if !finite(t.tau) || t.tau < 0 {
		return fmt.Errorf("trueskill: tau %v is not finite and non-negative: %w", t.tau, ErrInvalidOption)
	}

	if !finite(t.drawProbability) || !(t.drawProbability >= 0) || t.drawProbability >= certainDraw {
		return fmt.Errorf("trueskill: draw probability %v is not in the range from 0 to 1: %w",
			t.drawProbability, ErrInvalidOption)
	}

	return nil
}

// finite reports whether x is neither infinite nor NaN.
func finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
