package openskill

import "math"

// plackettLuce is the Plackett-Luce model of Weng and Lin (2011).
type plackettLuce struct{}

// newPlackettLuce returns the Plackett-Luce update rule.
func newPlackettLuce() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return plackettLuce{}
}

// plQuotientLimit is the range of the quotient mu / c, from minus the limit
// to plus the limit, within which the model exponentiates every quotient as
// it is, as the reference implementation does, so that every result stays as
// it was: exp(600) is about 3.8e260 and exp(-600) about 2.65e-261, far from
// the points where exp overflows (710) or vanishes (-745), and a sum of them
// cannot overflow, which would take some 5e47 sides. A quotient outside the
// range makes every sum reduce its terms by its own largest quotient: the
// factor cancels in each ratio the model forms, every exponential is at most
// 1 and every sum is at least 1, so none of them can overflow or vanish,
// whatever the means.
const plQuotientLimit = 600.0

// rate applies one match to sides given in ascending rank order.
func (plackettLuce) rate(cfg *modelConfig, sides []side) []side {
	scale := plC(cfg, sides) // c, the scale of the match in the paper

	return plRate(cfg, sides, scale, plTermsOf(sides, scale))
}

// plRate rates the sides in the order given from the terms of their quotients.
func plRate(cfg *modelConfig, sides []side, scale float64, terms plTerms) []side {
	a := plA(sides)
	result := make([]side, len(sides))

	for i, tr := range sides {
		omega, delta := plOmegaDelta(sides, i, scale, terms, a)
		gamma := math.Sqrt(tr.sigmaSquared) / scale
		result[i] = updatedSide(cfg, sides[i], omega, delta*gamma)
	}

	return result
}

// plTerms is what the model derives once per match from the quotient mu / c
// of every side, with c the scale of the match in the paper.
type plTerms struct {
	quotients    []float64 // mu / c of every side
	exponentials []float64 // exp(mu / c) of every side, nil once the sums are shifted
	shifts       []float64 // per team, the largest quotient of its sum once the sums are shifted, nil otherwise
	sums         []float64 // per team q, the sum over the teams that did not finish above q of the exponential each adds to q
}

// exponential returns the term team i adds to the sum of team q: exp(mu / c)
// as it is while no sum is shifted, and exp(mu / c - shifts[q]) otherwise.
func (t plTerms) exponential(i, q int) float64 {
	if t.exponentials == nil {
		return math.Exp(t.quotients[i] - t.shifts[q])
	}

	return t.exponentials[i]
}

// quotient returns the share of team i in the sum of team q.
func (t plTerms) quotient(i, q int) float64 { return t.exponential(i, q) / t.sums[q] }

// plTermsOf derives the terms of a match: unshifted while every quotient stays
// within plQuotientLimit on both sides, and shifted otherwise.
func plTermsOf(sides []side, c float64) plTerms {
	quotients := plQuotients(sides, c)

	smallest, largest := 0.0, 0.0
	for _, quotient := range quotients {
		smallest, largest = min(smallest, quotient), max(largest, quotient)
	}

	if smallest < -plQuotientLimit || largest > plQuotientLimit {
		return plShifted(sides, quotients)
	}

	return plUnshifted(sides, quotients)
}

// plQuotients returns mu / c of every side.
func plQuotients(sides []side, c float64) []float64 {
	quotients := make([]float64, len(sides))
	for i, s := range sides {
		quotients[i] = s.mu / c
	}

	return quotients
}

// plUnshifted returns the terms as the reference implementation computes them,
// with no sum reduced.
func plUnshifted(sides []side, quotients []float64) plTerms {
	exponentials := make([]float64, len(quotients))
	for i, quotient := range quotients {
		exponentials[i] = math.Exp(quotient)
	}

	terms := plTerms{quotients: quotients, exponentials: exponentials, shifts: nil, sums: nil}
	terms.sums = plSumQ(sides, terms)

	return terms
}

// plShifted returns the terms with every sum reduced by the largest quotient
// of the teams that did not finish above its team.
func plShifted(sides []side, quotients []float64) plTerms {
	shifts := make([]float64, len(sides))
	for q := range sides {
		shifts[q] = quotients[q] // team q is part of its own sum
		for j, other := range sides {
			if other.rank >= sides[q].rank {
				shifts[q] = max(shifts[q], quotients[j])
			}
		}
	}

	terms := plTerms{quotients: quotients, exponentials: nil, shifts: shifts, sums: nil}
	terms.sums = plSumQ(sides, terms)

	return terms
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
func plSumQ(sides []side, terms plTerms) []float64 {
	sums := make([]float64, len(sides))
	for i := range sides {
		for q := range sides {
			if sides[i].rank >= sides[q].rank {
				sums[q] += terms.exponential(i, q)
			}
		}
	}

	return sums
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
// of delta, from the terms of the match.
func plOmegaDelta(sides []side, i int, scale float64, terms plTerms, a []int) (float64, float64) {
	var omega, delta float64

	teamI := sides[i] // team i of the paper

	// q, every team of the match in the paper
	for other := range sides {
		if sides[other].rank > teamI.rank {
			continue
		}

		quotient := terms.quotient(i, other)
		if other == i {
			omega += (1 - quotient) / float64(a[other])
		} else {
			omega -= quotient / float64(a[other])
		}

		delta += quotient * (1 - quotient) / float64(a[other])
	}

	omega *= teamI.sigmaSquared / scale
	delta *= teamI.sigmaSquared / (scale * scale)

	return omega, delta
}
