package openskill

import "math"

// team is one squad as the pairwise models see it: its collective rating, its
// rank and the contribution weights of its members.
type team struct {
	teamRating

	rank    int
	weights []float64
}

// teamsOf returns one team per squad, in order.
func teamsOf(squads []squad) []team {
	ratings := teamRatings(squads)

	teams := make([]team, len(squads))
	for i, s := range squads {
		teams[i] = team{teamRating: ratings[i], rank: s.rank, weights: s.weights}
	}

	return teams
}

// fullPairing applies one match to squads given in ascending rank order,
// comparing every team with every other team of the match.
func fullPairing(cfg *modelConfig, squads []squad, pair pairFunc) []squad {
	return applyPairing(cfg, squads, func(teams []team, i int) (float64, float64) {
		return fullOmegaDelta(cfg, teams, i, pair)
	})
}

// partialPairing applies one match to squads given in ascending rank order,
// comparing each team only with the teams ranked within pairingWindow places
// of it and averaging the pair contributions.
func partialPairing(cfg *modelConfig, squads []squad, pair pairFunc) []squad {
	return applyPairing(cfg, squads, func(teams []team, i int) (float64, float64) {
		return windowOmegaDelta(cfg, teams, i, pair)
	})
}

// applyPairing rates every squad by the mean shift and variance shrinkage
// that omegaDelta derives from the teams of the match.
func applyPairing(cfg *modelConfig, squads []squad, omegaDelta func(teams []team, i int) (float64, float64)) []squad {
	teams := teamsOf(squads)
	result := make([]squad, len(squads))

	for i := range teams {
		omega, delta := omegaDelta(teams, i)
		result[i] = updatedSquad(cfg, squads[i], teams[i].teamRating, omega, delta)
	}

	return result
}

// updatedSquad returns a new squad holding the posterior skills of the prior
// squad.
func updatedSquad(cfg *modelConfig, prior squad, rating teamRating, omega, delta float64) squad {
	skills := make([]Skill, len(prior.skills))
	for j, skill := range prior.skills {
		skills[j] = posterior(cfg, skill, rating.sigmaSquared, omega, delta, weightOf(prior, j))
	}

	return squad{skills: skills, rank: prior.rank, weights: prior.weights}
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

// weightOf returns the contribution weight of member j; a squad without
// weights counts every member fully.
func weightOf(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
