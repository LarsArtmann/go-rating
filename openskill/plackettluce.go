package openskill

import "math"

// plackettLuce is the Plackett-Luce model of Weng and Lin (2011).
type plackettLuce struct{}

// newPlackettLuce returns the Plackett-Luce update rule.
func newPlackettLuce() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return plackettLuce{}
}

// rate applies one match to sides given in ascending rank order.
func (plackettLuce) rate(cfg *modelConfig, sides []side) []side {
	scale := plC(cfg, sides) // c, the scale of the match in the paper
	sumQ := plSumQ(sides, scale)
	a := plA(sides)
	result := make([]side, len(sides))

	for i, tr := range sides {
		omega, delta := plOmegaDelta(sides, i, scale, sumQ, a)
		gamma := math.Sqrt(tr.sigmaSquared) / scale
		result[i] = updatedSide(cfg, sides[i], omega, delta*gamma)
	}

	return result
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

// plSumQ returns, for every team q in order, the sum of exp(mu / c) over the
// teams ranked at least as well as q.
func plSumQ(sides []side, c float64) []float64 {
	sumQ := make([]float64, len(sides))
	for i, ti := range sides {
		summed := math.Exp(ti.mu / c)

		for q := range sides {
			if sides[i].rank >= sides[q].rank {
				sumQ[q] += summed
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
// of delta.
func plOmegaDelta(sides []side, i int, scale float64, sumQ []float64, a []int) (float64, float64) {
	var omega, delta float64

	teamI := sides[i]                     // team i of the paper
	muOverC := math.Exp(teamI.mu / scale) // mu / c, with c the paper's scale

	// q, every team of the match in the paper
	for other := range sides {
		quotient := muOverC / sumQ[other]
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
