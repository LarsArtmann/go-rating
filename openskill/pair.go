package openskill

import "math"

// pairFunc returns the contribution of one comparison with team q to the mean
// shift omega and the variance shrinkage delta of team i.
type pairFunc func(cfg *modelConfig, ti, tq side) (float64, float64)

// Named constants of the pair approximations, as the reference implementation
// defaults them.
const (
	// pairTieScore is the outcome score of two teams that share a rank: a tie
	// counts half a win.
	pairTieScore = 0.5
	// tmEpsilon is the draw margin of the Thurstone-Mosteller models: half the
	// width of the performance difference within which two teams count as level.
	tmEpsilon = 0.1
	// pairingWindow is the window size of a partial pairing: each team is
	// compared only with the teams this many places away or closer in rank order.
	pairingWindow = 4
)

// pairC returns the square root of the variances of the two teams plus twice
// the squared beta: the scale of their difference in performance.
func pairC(cfg *modelConfig, ti, tq teamRating) float64 {
	betaSquared := cfg.beta * cfg.beta

	return math.Sqrt(ti.sigmaSquared + tq.sigmaSquared + 2*betaSquared)
}

// btPiq returns the probability that team i outperforms team q in the
// Bradley-Terry models.
func btPiq(cfg *modelConfig, ti, tq teamRating) float64 {
	ciq := pairC(cfg, ti, tq)

	return 1 / (1 + math.Exp((tq.mu-ti.mu)/ciq))
}

// btOutcomeScore returns the score of team i against team q: 1 when team q
// ranks worse than team i, pairTieScore when they share a rank and 0 when team
// q ranks better.
func btOutcomeScore(teamI, teamQ side) float64 {
	switch {
	case teamQ.rank > teamI.rank:
		return 1
	case teamQ.rank == teamI.rank:
		return pairTieScore
	}

	return 0
}

// btPairSum returns the pair's contribution to omega and delta of team i in
// the Bradley-Terry models: the team's variance over the scale of the pair,
// times the surprise of the outcome for omega and the variance of that
// surprise for delta.
func btPairSum(cfg *modelConfig, teamI, teamQ side) (float64, float64) {
	ciq := pairC(cfg, teamI.teamRating, teamQ.teamRating)
	piq := btPiq(cfg, teamI.teamRating, teamQ.teamRating)
	sigmaSquaredToCiq := teamI.sigmaSquared / ciq
	gamma := math.Sqrt(teamI.sigmaSquared) / ciq

	omega := sigmaSquaredToCiq * (btOutcomeScore(teamI, teamQ) - piq)

	return omega, ((gamma * sigmaSquaredToCiq) / ciq) * piq * (1 - piq)
}

// tmPairSum returns the pair's contribution to omega and delta of team i in
// the Thurstone-Mosteller models, with ciq the scale of the pair as the model
// computes it: v and w when team q ranks better, their mirrors when team q
// ranks worse, and the tilde forms when the ranks are equal.
func tmPairSum(teamI, teamQ side, ciq float64) (float64, float64) {
	meanDifference := (teamI.mu - teamQ.mu) / ciq
	epsilonOverC := tmEpsilon / ciq
	sigmaSquaredToCiq := teamI.sigmaSquared / ciq

	scale := math.Sqrt(teamI.sigmaSquared) / ciq * sigmaSquaredToCiq / ciq
	switch {
	case teamQ.rank > teamI.rank:
		return sigmaSquaredToCiq * v(meanDifference, epsilonOverC), scale * w(meanDifference, epsilonOverC)
	case teamQ.rank < teamI.rank:
		return -sigmaSquaredToCiq * v(-meanDifference, epsilonOverC), scale * w(-meanDifference, epsilonOverC)
	default:
		return sigmaSquaredToCiq * vt(meanDifference, epsilonOverC), scale * wt(meanDifference, epsilonOverC)
	}
}

// fullOmegaDelta sums, over every other team, the contributions pair gives to
// the mean shift omega and the variance shrinkage delta of team i.
func fullOmegaDelta(cfg *modelConfig, sides []side, i int, pair pairFunc) (float64, float64) {
	var omega, delta float64

	for q, tq := range sides {
		if q == i {
			continue
		}

		pairOmega, pairDelta := pair(cfg, sides[i], tq)
		omega += pairOmega
		delta += pairDelta
	}

	return omega, delta
}

// windowOmegaDelta averages, over the teams within pairingWindow places of
// team i, the contributions pair gives to the mean shift omega and the
// variance shrinkage delta of team i. A match has at least two sides, so the
// window of every team holds at least one other team to compare it with.
func windowOmegaDelta(cfg *modelConfig, sides []side, i int, pair pairFunc) (float64, float64) {
	start, end := max(0, i-pairingWindow), min(len(sides), i+pairingWindow+1)

	var omega, delta float64

	comparisons := 0

	for q := start; q < end; q++ {
		if q == i {
			continue
		}

		pairOmega, pairDelta := pair(cfg, sides[i], sides[q])
		omega += pairOmega
		delta += pairDelta
		comparisons++
	}

	count := float64(comparisons)

	return omega / count, delta / count
}

// tmPairing returns the pair contribution of a Thurstone-Mosteller model on
// the scale factor times the scale of the pair: the full pairing uses the
// scale itself, the partial pairing twice the scale, as the reference
// implementation computes them.
func tmPairing(factor float64) pairFunc {
	return func(cfg *modelConfig, teamI, teamQ side) (float64, float64) {
		scale := factor * pairC(cfg, teamI.teamRating, teamQ.teamRating)

		return tmPairSum(teamI, teamQ, scale)
	}
}
