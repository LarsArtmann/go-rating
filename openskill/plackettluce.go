package openskill

import "math"

// plackettLuce is the Plackett-Luce model of Weng and Lin (2011).
type plackettLuce struct{}

// newPlackettLuce returns the Plackett-Luce update rule.
func newPlackettLuce() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return plackettLuce{}
}

// rate applies one match to squads given in ascending rank order.
func (plackettLuce) rate(cfg *modelConfig, squads []squad) []squad {
	trs := plTeamRatings(squads)
	scale := plC(cfg, trs) // c, the scale of the match in the paper
	sumQ := plSumQ(trs, scale)
	a := plA(trs)
	result := make([]squad, len(squads))

	for i, tr := range trs {
		omega, delta := plOmegaDelta(trs, i, scale, sumQ, a)
		gamma := math.Sqrt(tr.sigmaSquared) / scale
		result[i] = plUpdatedSquad(cfg, squads[i], tr, omega, delta, gamma)
	}

	return result
}

// plTeam is a team rating together with the squad's rank.
type plTeam struct {
	teamRating

	rank int
}

// plTeamRatings returns one plTeam per squad, in order.
func plTeamRatings(squads []squad) []plTeam {
	ratings := teamRatings(squads)

	trs := make([]plTeam, len(squads))
	for i, s := range squads {
		trs[i] = plTeam{teamRating: ratings[i], rank: s.rank}
	}

	return trs
}

// plC returns the square root of the sum over teams of the team variance plus
// the squared beta.
func plC(cfg *modelConfig, trs []plTeam) float64 {
	betaSquared := cfg.beta * cfg.beta

	total := 0.0
	for _, tr := range trs {
		total += tr.sigmaSquared + betaSquared
	}

	return math.Sqrt(total)
}

// plSumQ returns, for every team q in order, the sum of exp(mu / c) over the
// teams ranked at least as well as q.
func plSumQ(trs []plTeam, c float64) []float64 {
	sumQ := make([]float64, len(trs))
	for i, ti := range trs {
		summed := math.Exp(ti.mu / c)

		for q := range trs {
			if trs[i].rank >= trs[q].rank {
				sumQ[q] += summed
			}
		}
	}

	return sumQ
}

// plA returns, for every team in order, how many teams share its rank.
func plA(trs []plTeam) []int {
	a := make([]int, len(trs))
	for i := range trs {
		for q := range trs {
			if trs[q].rank == trs[i].rank {
				a[i]++
			}
		}
	}

	return a
}

// plOmegaDelta returns the omega and delta of team i before the gamma scaling
// of delta.
func plOmegaDelta(trs []plTeam, i int, scale float64, sumQ []float64, a []int) (float64, float64) {
	var omega, delta float64

	team := trs[i]                       // team i of the paper
	muOverC := math.Exp(team.mu / scale) // mu / c, with c the paper's scale

	// q, every team of the match in the paper
	for other := range trs {
		quotient := muOverC / sumQ[other]
		if trs[other].rank <= team.rank {
			delta += quotient * (1 - quotient) / float64(a[other])
			if other == i {
				omega += (1 - quotient) / float64(a[other])
			} else {
				omega -= quotient / float64(a[other])
			}
		}
	}

	omega *= team.sigmaSquared / scale
	delta *= team.sigmaSquared / (scale * scale)

	return omega, delta
}

// plUpdatedSquad returns a new squad holding the posterior skills of the
// given squad.
func plUpdatedSquad(cfg *modelConfig, original squad, tr plTeam, omega, delta, gamma float64) squad {
	delta *= gamma

	skills := make([]Skill, len(original.skills))
	for j, skill := range original.skills {
		skills[j] = plPosterior(cfg, skill, tr, omega, delta, plWeight(original, j))
	}

	return squad{skills: skills, rank: original.rank, weights: original.weights}
}

// plPosterior returns the posterior skill of one member.
func plPosterior(cfg *modelConfig, skill Skill, tr plTeam, omega, delta, weight float64) Skill {
	share := skill.Sigma * skill.Sigma / tr.sigmaSquared
	if omega >= 0 {
		skill.Mu += share * omega * weight
		skill.Sigma *= math.Sqrt(max(1-share*delta*weight, cfg.kappa))

		return skill
	}

	skill.Mu += share * omega / weight
	skill.Sigma *= math.Sqrt(max(1-share*delta/weight, cfg.kappa))

	return skill
}

// plWeight returns the contribution weight of member j; a squad without
// weights counts every member fully.
func plWeight(s squad, j int) float64 {
	if s.weights == nil {
		return 1
	}

	return s.weights[j]
}
