package openskill

import "math"

// plackettLuce is the Plackett-Luce model of Weng and Lin (2011).
type plackettLuce struct{}

// newPlackettLuce returns the Plackett-Luce update rule.
func newPlackettLuce() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return plackettLuce{}
}

// plQuotientLimit is the largest mu / c the model exponentiates as it is.
// Above it every quotient is reduced by the largest one before Exp: the
// common factor cancels in every ratio the model forms, and an exponential
// of a difference is at most 1, so it cannot overflow, where exp(710)
// already leaves the float64 range. The limit sits well below that point so
// that the sum of the exponentials of a match cannot overflow either:
// exp(600) is about 3.8e260, and it would take some 1e47 of them. Below the
// limit nothing is subtracted, so every result stays as it was.
const plQuotientLimit = 600.0

// rate applies one match to sides given in ascending rank order.
func (plackettLuce) rate(cfg *modelConfig, sides []side) []side {
	scale := plC(cfg, sides) // c, the scale of the match in the paper

	return plRate(cfg, sides, scale, plExponentials(sides, scale))
}

// plRate rates the sides in the order given from the exponentials of their
// mu / c, all under one common factor that cancels in every quotient.
func plRate(cfg *modelConfig, sides []side, scale float64, exponentials []float64) []side {
	sumQ := plSumQ(sides, exponentials)
	a := plA(sides)
	result := make([]side, len(sides))

	for i, tr := range sides {
		omega, delta := plOmegaDelta(sides, i, scale, exponentials[i], sumQ, a)
		gamma := math.Sqrt(tr.sigmaSquared) / scale
		result[i] = updatedSide(cfg, sides[i], omega, delta*gamma)
	}

	return result
}

// plExponentials returns exp(mu / c) of every side, each reduced by the
// largest quotient when that exceeds plQuotientLimit and unshifted otherwise.
func plExponentials(sides []side, c float64) []float64 {
	quotients := make([]float64, len(sides))
	largest := 0.0
	for i, s := range sides {
		quotients[i] = s.mu / c
		largest = max(largest, quotients[i])
	}

	shift := 0.0
	if largest > plQuotientLimit {
		shift = largest
	}

	for i, quotient := range quotients {
		quotients[i] = math.Exp(quotient - shift)
	}

	return quotients
}

// plC returns the square root of the sum over teams of the team variance plus
// the squared beta.
func plC(cfg *modelConfig, sides []side) float64 {
	betaSquared := cfg.beta * cfg.beta

	total := 0.0
	for _, tr := range sides {
		total += tr.sigmaSquared + betaSquared
	}

	return math.Sqrt(total)
}

// plSumQ returns, for every team q in order, the sum of the exponentials of
// the teams that did not finish above q, ties included.
func plSumQ(sides []side, exponentials []float64) []float64 {
	sumQ := make([]float64, len(sides))
	for i := range sides {
		for q := range sides {
			if sides[i].rank >= sides[q].rank {
				sumQ[q] += exponentials[i]
			}
		}
	}

	return sumQ
}

// plA returns, for every team in order, how many teams share its rank.
func plA(sides []side) []int {
	a := make([]int, len(sides))
	for i := range sides {
		for q := range sides {
			if sides[q].rank == sides[i].rank {
				a[i]++
			}
		}
	}

	return a
}

// plOmegaDelta returns the omega and delta of team i before the gamma scaling
// of delta, from its exponential and the sums over the match.
func plOmegaDelta(sides []side, i int, scale, exponential float64, sumQ []float64, a []int) (float64, float64) {
	var omega, delta float64

	teamI := sides[i] // team i of the paper

	// q, every team of the match in the paper
	for other := range sides {
		quotient := exponential / sumQ[other]
		if sides[other].rank <= teamI.rank {
			delta += quotient * (1 - quotient) / float64(a[other])
			if other == i {
				omega += (1 - quotient) / float64(a[other])
			} else {
				omega -= quotient / float64(a[other])
			}
		}
	}

	omega *= teamI.sigmaSquared / scale
	delta *= teamI.sigmaSquared / (scale * scale)

	return omega, delta
}
