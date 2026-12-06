package openskill

import "math"

// tmpEpsilon is the draw margin of the Thurstone-Mosteller models: half the
// width of the performance difference within which two teams count as level.
// It is the reference implementation's default.
const tmpEpsilon = 0.1

// tmpWindow is the reference implementation's default window size: each team
// is compared only with the teams this many places away or closer in rank
// order.
const tmpWindow = 4

// thurstoneMostellerPartial is the Thurstone-Mosteller model of Weng and Lin
// (2011) with partial pairing: each team is compared only with the teams
// ranked within tmpWindow places of it (in ascending rank order), using the
// truncated V and W functions when the two teams share a rank, and the summed
// mean shift and variance shrinkage are divided by the number of those
// comparisons.
type thurstoneMostellerPartial struct{}

// newThurstoneMostellerPartial returns the Thurstone-Mosteller partial-pairing update rule.
func newThurstoneMostellerPartial() rater { return thurstoneMostellerPartial{} }

// rate applies one match to squads given in ascending rank order.
func (thurstoneMostellerPartial) rate(cfg *modelConfig, squads []squad) []squad {
	teams := tmpTeams(squads)
	result := make([]squad, len(squads))

	for i := range teams {
		omega, delta := tmpOmegaDelta(cfg, teams, i)
		result[i] = tmpUpdatedSquad(cfg, squads[i], teams[i], omega, delta)
	}

	return result
}

// tmpTeam is one squad as the model sees it: its collective rating and rank.
type tmpTeam struct {
	teamRating

	rank int
}

// tmpTeams returns one tmpTeam per squad, in order.
func tmpTeams(squads []squad) []tmpTeam {
	ratings := teamRatings(squads)

	teams := make([]tmpTeam, len(squads))
	for i, s := range squads {
		teams[i] = tmpTeam{teamRating: ratings[i], rank: s.rank}
	}

	return teams
}

// tmpPairSum returns the pair's contribution to omega and delta, from the
// point of view of team i: v and w when team q ranks better, their mirrors
// when team q ranks worse, and the tilde forms when the ranks are equal.
func tmpPairSum(cfg *modelConfig, ti, tq tmpTeam) (omega, delta float64) {
	ciq := tmpC(cfg, ti.teamRating, tq.teamRating)
	x := (ti.mu - tq.mu) / ciq
	e := tmpEpsilon / ciq
	sigmaSquaredToCiq := ti.sigmaSquared / ciq

	scale := tmpGamma(cfg, ti.teamRating, tq.teamRating) * sigmaSquaredToCiq / ciq
	switch {
	case tq.rank > ti.rank:
		omega = sigmaSquaredToCiq * v(x, e)
		delta = scale * w(x, e)
	case tq.rank < ti.rank:
		omega = -sigmaSquaredToCiq * v(-x, e)
		delta = scale * w(-x, e)
	default:
		omega = sigmaSquaredToCiq * vt(x, e)
		delta = scale * wt(x, e)
	}

	return omega, delta
}

// tmpC returns twice the square root of the variances of the two teams plus
// twice the squared beta: the scale of their difference in performance, as the
// partial-pairing reference computes it.
func tmpC(cfg *modelConfig, ti, tq teamRating) float64 {
	betaSquared := cfg.beta * cfg.beta

	return 2 * math.Sqrt(ti.sigmaSquared+tq.sigmaSquared+2*betaSquared)
}

// tmpGamma returns the default gamma of the model: the team's standard
// deviation over the scale of the pair.
func tmpGamma(cfg *modelConfig, ti, tq teamRating) float64 {
	return math.Sqrt(ti.sigmaSquared) / tmpC(cfg, ti, tq)
}

// tmpOmegaDelta averages, over the teams within the window of team i, the
// mean shift omega and the variance shrinkage delta of team i.
func tmpOmegaDelta(cfg *modelConfig, teams []tmpTeam, i int) (omega, delta float64) {
	ti := teams[i]
	start, end := max(0, i-tmpWindow), min(len(teams), i+tmpWindow+1)
	comparisons := 0

	for q := start; q < end; q++ {
		if q == i {
			continue
		}

		pairOmega, pairDelta := tmpPairSum(cfg, ti, teams[q])
		omega += pairOmega
		delta += pairDelta
		comparisons++
	}

	if comparisons == 0 {
		return 0, 0
	}

	return omega / float64(comparisons), delta / float64(comparisons)
}

// tmpUpdatedSquad returns a new squad holding the posterior skills of squad s.
func tmpUpdatedSquad(cfg *modelConfig, s squad, team tmpTeam, omega, delta float64) squad {
	skills := make([]Skill, len(s.skills))
	for j, skill := range s.skills {
		skills[j] = tmpPosterior(cfg, skill, team, omega, delta, tmpWeight(s, j))
	}

	return squad{skills: skills, rank: s.rank, weights: s.weights}
}

// tmpPosterior returns the posterior skill of one member. A member counts
// fully in both the mean shift and the variance shrinkage, scaled by weight
// when omega is not negative and by its reciprocal otherwise.
func tmpPosterior(cfg *modelConfig, skill Skill, team tmpTeam, omega, delta, weight float64) Skill {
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

// tmpWeight returns the contribution weight of member j; a squad without
// weights counts every member fully.
func tmpWeight(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
