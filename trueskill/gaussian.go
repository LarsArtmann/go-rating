// Package trueskill implements TrueSkill skill rating as a factor graph
// whose Gaussian messages are carried in precision-mean form.
//
// TrueSkill is a trademark of Microsoft Corporation. This package is an
// independent implementation of the published algorithm and is not
// affiliated with Microsoft.
package trueskill

import "math"

// gaussian is a normal distribution in precision-mean form: pi is the inverse
// variance and tau the mean divided by the variance.
type gaussian struct{ pi, tau float64 }

// newGaussian returns a gaussian with mean mu and standard deviation sigma,
// so that pi is one over the variance and tau the mean over the variance.
func newGaussian(mu, sigma float64) gaussian {
	variance := sigma * sigma

	return gaussian{pi: 1 / variance, tau: mu / variance}
}

// mu returns the mean of the distribution, tau divided by pi, and 0 when pi
// is 0.
func (g gaussian) mu() float64 {
	if g.pi == 0 {
		return 0
	}

	return g.tau / g.pi
}

// sigma returns the standard deviation of the distribution, one over the
// square root of pi, and positive infinity when pi is 0.
func (g gaussian) sigma() float64 {
	if g.pi == 0 {
		return math.Inf(1)
	}

	return 1 / math.Sqrt(g.pi)
}

// mul returns the product of g and o, a gaussian in which the precision-mean
// components of both operands add.
func (g gaussian) mul(o gaussian) gaussian {
	return gaussian{pi: g.pi + o.pi, tau: g.tau + o.tau}
}

// div returns the quotient of g and o, a gaussian in which the precision-mean
// components of o subtract from those of g.
func (g gaussian) div(o gaussian) gaussian {
	return gaussian{pi: g.pi - o.pi, tau: g.tau - o.tau}
}
