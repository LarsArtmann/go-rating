package openskill

import "math"

// btpWindow is the reference implementation's default window size: each team
// is compared only with the teams this many places away or closer in rank
// order.
const btpWindow = 4

// btpTieScore is the outcome score of two teams that share a rank: a tie
// counts half a win.
const btpTieScore = 0.5

// bradleyTerryPartial is the Bradley-Terry model of Weng and Lin (2011) with
// partial pairing: each team is compared only with the teams ranked within
// btpWindow places of it (in ascending rank order), and the summed mean shift
// and variance shrinkage are divided by the number of those comparisons.
type bradleyTerryPartial struct{}

// newBradleyTerryPartial returns the Bradley-Terry partial-pairing update rule.
func newBradleyTerryPartial() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return bradleyTerryPartial{}
}

// rate applies one match to squads given in ascending rank order.
func (bradleyTerryPartial) rate(cfg *modelConfig, squads []squad) []squad {
	teams := btpTeams(squads)
	result := make([]squad, len(squads))

	for i := range teams {
		omega, delta := btpOmegaDelta(cfg, teams, i)
		result[i] = btpUpdatedSquad(cfg, squads[i], teams[i], omega, delta)
	}

	return result
}

// btpTeam is one squad as the model sees it: its collective rating, its rank
// and the contribution weights of its members.
type btpTeam struct {
	teamRating

	rank    int
	weights []float64
}

// btpTeams returns one btpTeam per squad, in order.
func btpTeams(squads []squad) []btpTeam {
	trs := teamRatings(squads)

	teams := make([]btpTeam, len(squads))
	for i, s := range squads {
		teams[i] = btpTeam{teamRating: trs[i], rank: s.rank, weights: s.weights}
	}

	return teams
}

// btpPairC returns the square root of the variances of the two teams plus
// twice the squared beta: the scale of their difference in performance.
func btpPairC(cfg *modelConfig, ti, tq teamRating) float64 {
	betaSquared := cfg.beta * cfg.beta

	return math.Sqrt(ti.sigmaSquared + tq.sigmaSquared + 2*betaSquared)
}

// btpPiq returns the probability that team i outperforms team q.
func btpPiq(cfg *modelConfig, ti, tq teamRating) float64 {
	ciq := btpPairC(cfg, ti, tq)

	return 1 / (1 + math.Exp((tq.mu-ti.mu)/ciq))
}

// btpOutcomeScore returns 1 when team q ranks better than team i, btpTieScore
// when they share a rank and 0 when team q ranks worse.
func btpOutcomeScore(teamI, teamQ btpTeam) float64 {
	switch {
	case teamQ.rank > teamI.rank:
		return 1
	case teamQ.rank == teamI.rank:
		return btpTieScore
	}

	return 0
}

// btpWindowBounds returns the half-open range of team indices that team i is
// compared with: at most btpWindow places on either side, clipped to the
// match.
func btpWindowBounds(i, numTeams int) (int, int) {
	return max(0, i-btpWindow), min(numTeams, i+btpWindow+1)
}

// btpOmegaDelta averages, over the teams within the window of team i, the
// mean shift omega and the variance shrinkage delta of team i.
func btpOmegaDelta(cfg *modelConfig, teams []btpTeam, i int) (float64, float64) {
	teamI := teams[i] // team i in Weng and Lin (2011)
	start, end := btpWindowBounds(i, len(teams))
	omegaSum, deltaSum, comparisons := 0.0, 0.0, 0

	for q := start; q < end; q++ {
		if q == i {
			continue
		}

		tq := teams[q]
		ciq := btpPairC(cfg, teamI.teamRating, tq.teamRating)
		piq := btpPiq(cfg, teamI.teamRating, tq.teamRating)
		sigmaSquaredToCiq := teamI.sigmaSquared / ciq
		omegaSum += sigmaSquaredToCiq * (btpOutcomeScore(teamI, tq) - piq)
		gamma := math.Sqrt(teamI.sigmaSquared) / ciq
		deltaSum += ((gamma * sigmaSquaredToCiq) / ciq) * piq * (1 - piq)
		comparisons++
	}

	if comparisons == 0 {
		return 0, 0
	}

	return omegaSum / float64(comparisons), deltaSum / float64(comparisons)
}

// btpUpdatedSquad returns a new squad holding the posterior skills of the
// prior squad.
func btpUpdatedSquad(cfg *modelConfig, prior squad, team btpTeam, omega, delta float64) squad {
	skills := make([]Skill, len(prior.skills))
	for j, skill := range prior.skills {
		skills[j] = btpPosterior(cfg, skill, team, omega, delta, btpWeight(prior, j))
	}

	return squad{skills: skills, rank: prior.rank, weights: prior.weights}
}

// btpPosterior returns the posterior skill of one member. A member counts
// fully in both the mean shift and the variance shrinkage, scaled by weight
// when omega is not negative and by its reciprocal otherwise.
func btpPosterior(cfg *modelConfig, skill Skill, team btpTeam, omega, delta, weight float64) Skill {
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

// btpWeight returns the contribution weight of member j; a squad without
// weights counts every member fully.
func btpWeight(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
