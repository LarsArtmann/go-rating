package openskill

import "math"

// tmfEpsilon is the draw margin of the Thurstone-Mosteller models: half the
// width of the performance difference within which two teams count as level.
// It is the reference implementation's default.
const tmfEpsilon = 0.1

// thurstoneMostellerFull is the Thurstone-Mosteller model of Weng and Lin
// (2011) with full pairing: every team is compared with every other team of
// the match, against each of them once, using the truncated V and W
// functions when the two teams share a rank.
type thurstoneMostellerFull struct{}

// newThurstoneMostellerFull returns the Thurstone-Mosteller full-pairing update rule.
func newThurstoneMostellerFull() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return thurstoneMostellerFull{}
}

// rate applies one match to squads given in ascending rank order.
func (thurstoneMostellerFull) rate(cfg *modelConfig, squads []squad) []squad {
	teams := tmfTeams(squads)
	result := make([]squad, len(squads))

	for i := range teams {
		omega, delta := tmfOmegaDelta(cfg, teams, i)
		result[i] = tmfUpdatedSquad(cfg, squads[i], teams[i], omega, delta)
	}

	return result
}

// tmfTeam is one squad as the model sees it: its collective rating and rank.
type tmfTeam struct {
	teamRating

	rank int
}

// tmfTeams returns one tmfTeam per squad, in order.
func tmfTeams(squads []squad) []tmfTeam {
	ratings := teamRatings(squads)

	teams := make([]tmfTeam, len(squads))
	for i, s := range squads {
		teams[i] = tmfTeam{teamRating: ratings[i], rank: s.rank}
	}

	return teams
}

// tmfPairSum returns the pair's contribution to omega and delta, from the
// point of view of team i: v and w when team q ranks better, their mirrors
// when team q ranks worse, and the tilde forms when the ranks are equal.
func tmfPairSum(cfg *modelConfig, ti, tq tmfTeam) (float64, float64) {
	ciq := tmfC(cfg, ti.teamRating, tq.teamRating)
	meanDifference := (ti.mu - tq.mu) / ciq // x, the standardized difference (mu_i - mu_q)/c of the paper
	epsilonOverC := tmfEpsilon / ciq         // e, the draw margin epsilon over c of the paper
	sigmaSquaredToCiq := ti.sigmaSquared / ciq

	var omega, delta float64

	scale := tmfGamma(cfg, ti.teamRating, tq.teamRating) * sigmaSquaredToCiq / ciq
	switch {
	case tq.rank > ti.rank:
		omega = sigmaSquaredToCiq * v(meanDifference, epsilonOverC)
		delta = scale * w(meanDifference, epsilonOverC)
	case tq.rank < ti.rank:
		omega = -sigmaSquaredToCiq * v(-meanDifference, epsilonOverC)
		delta = scale * w(-meanDifference, epsilonOverC)
	default:
		omega = sigmaSquaredToCiq * vt(meanDifference, epsilonOverC)
		delta = scale * wt(meanDifference, epsilonOverC)
	}

	return omega, delta
}

// tmfC returns the square root of the variances of the two teams plus twice
// the squared beta: the scale of their difference in performance.
func tmfC(cfg *modelConfig, ti, tq teamRating) float64 {
	betaSquared := cfg.beta * cfg.beta

	return math.Sqrt(ti.sigmaSquared + tq.sigmaSquared + 2*betaSquared)
}

// tmfGamma returns the default gamma of the model: the team's standard
// deviation over the scale of the pair.
func tmfGamma(cfg *modelConfig, ti, tq teamRating) float64 {
	return math.Sqrt(ti.sigmaSquared) / tmfC(cfg, ti, tq)
}

// tmfOmegaDelta sums, over every other team, the mean shift omega and the
// variance shrinkage delta of team i.
func tmfOmegaDelta(cfg *modelConfig, teams []tmfTeam, i int) (float64, float64) {
	var omega, delta float64

	for q, tq := range teams {
		if q == i {
			continue
		}

		pairOmega, pairDelta := tmfPairSum(cfg, teams[i], tq)
		omega += pairOmega
		delta += pairDelta
	}

	return omega, delta
}

// tmfUpdatedSquad returns a new squad holding the posterior skills of the
// given squad.
func tmfUpdatedSquad(cfg *modelConfig, original squad, team tmfTeam, omega, delta float64) squad {
	skills := make([]Skill, len(original.skills))
	for j, skill := range original.skills {
		skills[j] = tmfPosterior(cfg, skill, team, omega, delta, tmfWeight(original, j))
	}

	return squad{skills: skills, rank: original.rank, weights: original.weights}
}

// tmfPosterior returns the posterior skill of one member. A member counts
// fully in both the mean shift and the variance shrinkage, scaled by weight
// when omega is not negative and by its reciprocal otherwise.
func tmfPosterior(cfg *modelConfig, skill Skill, team tmfTeam, omega, delta, weight float64) Skill {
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

// tmfWeight returns the contribution weight of member j; a squad without
// weights counts every member fully.
func tmfWeight(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
