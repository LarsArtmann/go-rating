package openskill

import "math"

// bradleyTerryFull is the Bradley-Terry model of Weng and Lin (2011) with
// full pairing: every team is compared with every other team of the match.
type bradleyTerryFull struct{}

// newBradleyTerryFull returns the Bradley-Terry full-pairing update rule.
func newBradleyTerryFull() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return bradleyTerryFull{}
}

// btfTieScore is the outcome score of two teams that share a rank: neither
// team outperforms the other.
const btfTieScore = 0.5

// rate applies one match to squads given in ascending rank order.
func (bradleyTerryFull) rate(cfg *modelConfig, squads []squad) []squad {
	trs := teamRatings(squads)
	teams := btfTeams(squads, trs)
	result := make([]squad, len(squads))

	for i := range teams {
		omega, delta := btfOmegaDelta(cfg, teams, i)
		result[i] = btfUpdatedSquad(cfg, squads[i], teams[i], omega, delta)
	}

	return result
}

// btfTeam is one squad as the model sees it: its collective rating, its rank
// and the contribution weights of its members.
type btfTeam struct {
	teamRating

	rank    int
	weights []float64
}

// btfTeams returns one btfTeam per squad, in order.
func btfTeams(squads []squad, trs []teamRating) []btfTeam {
	teams := make([]btfTeam, len(squads))
	for i, s := range squads {
		teams[i] = btfTeam{teamRating: trs[i], rank: s.rank, weights: s.weights}
	}

	return teams
}

// btfPairC returns the square root of the variances of the two teams plus
// twice the squared beta: the scale of their difference in performance.
func btfPairC(cfg *modelConfig, ti, tq teamRating) float64 {
	betaSquared := cfg.beta * cfg.beta

	return math.Sqrt(ti.sigmaSquared + tq.sigmaSquared + 2*betaSquared)
}

// btfPiq returns the probability that team i outperforms team q.
func btfPiq(cfg *modelConfig, ti, tq teamRating) float64 {
	ciq := btfPairC(cfg, ti, tq)

	return 1 / (1 + math.Exp((tq.mu-ti.mu)/ciq))
}

// btfGamma returns the default gamma of the model: the team's standard
// deviation over the scale of the pair.
func btfGamma(cfg *modelConfig, ti, tq teamRating) float64 {
	return math.Sqrt(ti.sigmaSquared) / btfPairC(cfg, ti, tq)
}

// btfOutcomeScore returns 1 when team q ranks better than team i, btfTieScore
// when they share a rank and 0 when team q ranks worse.
func btfOutcomeScore(teamI, teamQ btfTeam) float64 {
	switch {
	case teamQ.rank > teamI.rank:
		return 1
	case teamQ.rank == teamI.rank:
		return btfTieScore
	}

	return 0
}

// btfOmegaDelta sums, over every other team, the mean shift omega and the
// variance shrinkage delta of team i.
func btfOmegaDelta(cfg *modelConfig, teams []btfTeam, i int) (float64, float64) {
	teamI := teams[i] // team i in Weng and Lin (2011)
	omegaSum, deltaSum := 0.0, 0.0

	for q, teamQ := range teams { // team q in Weng and Lin (2011)
		if q == i {
			continue
		}

		ciq := btfPairC(cfg, teamI.teamRating, teamQ.teamRating)
		piq := btfPiq(cfg, teamI.teamRating, teamQ.teamRating)
		sigmaSquaredToCiq := teamI.sigmaSquared / ciq
		omegaSum += sigmaSquaredToCiq * (btfOutcomeScore(teamI, teamQ) - piq)
		gamma := btfGamma(cfg, teamI.teamRating, teamQ.teamRating)
		deltaSum += ((gamma * sigmaSquaredToCiq) / ciq) * piq * (1 - piq)
	}

	return omegaSum, deltaSum
}

// btfUpdatedSquad returns a new squad holding the posterior skills of the
// prior squad.
func btfUpdatedSquad(cfg *modelConfig, prior squad, team btfTeam, omega, delta float64) squad {
	skills := make([]Skill, len(prior.skills))
	for j, skill := range prior.skills {
		skills[j] = btfPosterior(cfg, skill, team, omega, delta, btfWeight(prior, j))
	}

	return squad{skills: skills, rank: prior.rank, weights: prior.weights}
}

// btfPosterior returns the posterior skill of one member. A member counts
// fully in both the mean shift and the variance shrinkage, scaled by weight
// when omega is not negative and by its reciprocal otherwise.
func btfPosterior(cfg *modelConfig, skill Skill, team btfTeam, omega, delta, weight float64) Skill {
	share := skill.Sigma * skill.Sigma / team.sigmaSquared
	if omega >= 0 {
		skill.Mu += share * omega * weight
		skill.Sigma *= math.Sqrt(max(1-share*delta*weight, cfg.kappa))

		return skill
	}

	skill.Mu += share * omega / weight
	skill.Sigma *= math.Sqrt(max(1-share*delta/weight, cfg.kappa))

	return skill
}

// btfWeight returns the contribution weight of member j; a squad without
// weights counts every member fully.
func btfWeight(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
