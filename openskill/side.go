package openskill

import (
	"math"
	"slices"
)

// singles wraps every skill in its own one-member team.
func singles(skills []Skill) [][]Skill {
	teams := make([][]Skill, len(skills))
	for i, skill := range skills {
		teams[i] = []Skill{skill}
	}

	return teams
}

// buildSides copies every skill with the dynamics applied, attaches the normalized weights and the rank: the index of its first occurrence in the ascending ranks, and sums the copied skills into the collective rating.
func buildSides(teams [][]Skill, ranks []int, weights [][]float64, tau float64) []side {
	sorted := slices.Clone(ranks)
	slices.Sort(sorted)

	sides := make([]side, len(teams))
	for i, team := range teams {
		rank, teamWeights := i, []float64(nil)
		if ranks != nil {
			rank = slices.Index(sorted, ranks[i])
		}

		if weights != nil {
			teamWeights = normalizeWeights(weights[i])
		}

		sides[i].rank, sides[i].weights = rank, teamWeights

		for _, skill := range team {
			skill.Sigma = math.Sqrt(skill.Sigma*skill.Sigma + tau*tau)
			sides[i].skills = append(sides[i].skills, skill)
		}

		sides[i].teamRating = ratingOf(sides[i].skills)
	}

	return sides
}

// sideRanks returns the rank of every side, in order.
func sideRanks(sides []side) []int {
	ranks := make([]int, len(sides))
	for i, s := range sides {
		ranks[i] = s.rank
	}

	return ranks
}

// fullPairing applies one match to sides given in ascending rank order,
// comparing every side with every other side of the match.
func fullPairing(cfg *modelConfig, sides []side, pair pairFunc) []side {
	return applyPairing(cfg, sides, func(match []side, i int) (float64, float64) {
		return fullOmegaDelta(cfg, match, i, pair)
	})
}

// partialPairing applies one match to sides given in ascending rank order,
// comparing each side only with the sides ranked within pairingWindow places
// of it and averaging the pair contributions.
func partialPairing(cfg *modelConfig, sides []side, pair pairFunc) []side {
	return applyPairing(cfg, sides, func(match []side, i int) (float64, float64) {
		return windowOmegaDelta(cfg, match, i, pair)
	})
}

// applyPairing rates every side by the mean shift and variance shrinkage
// that omegaDelta derives from the sides of the match.
func applyPairing(cfg *modelConfig, sides []side, omegaDelta func(match []side, i int) (float64, float64)) []side {
	result := make([]side, len(sides))

	for i := range sides {
		omega, delta := omegaDelta(sides, i)
		result[i] = updatedSide(cfg, sides[i], omega, delta)
	}

	return result
}

// updatedSide returns a new side holding the posterior skills of the prior
// side and the collective rating summed from them.
func updatedSide(cfg *modelConfig, prior side, omega, delta float64) side {
	skills := make([]Skill, len(prior.skills))
	for j, skill := range prior.skills {
		skills[j] = posterior(cfg, skill, prior.sigmaSquared, omega, delta, weightOf(prior, j))
	}

	return side{teamRating: ratingOf(skills), skills: skills, rank: prior.rank, weights: prior.weights}
}

// posterior returns the posterior skill of one member of a team whose
// variance is teamSigmaSquared. A member counts in both the mean shift and
// the variance shrinkage in proportion to its share of the team's variance,
// scaled by its weight when omega is not negative and by the reciprocal of
// the weight otherwise.
func posterior(cfg *modelConfig, skill Skill, teamSigmaSquared, omega, delta, weight float64) Skill {
	share := skill.Sigma * skill.Sigma / teamSigmaSquared
	if omega >= 0 {
		skill.Mu += share * omega * weight
		skill.Sigma *= math.Sqrt(max(1-share*delta*weight, cfg.kappa))

		return skill
	}

	skill.Mu += share * omega / weight
	skill.Sigma *= math.Sqrt(max(1-share*delta/weight, cfg.kappa))

	return skill
}

// weightOf returns the contribution weight of member j; a side without
// weights counts every member as weightFloor.
func weightOf(s side, j int) float64 {
	if s.weights == nil {
		return weightFloor
	}

	return s.weights[j]
}
