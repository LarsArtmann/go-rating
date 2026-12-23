package trueskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// maxPorts is the number of ports a node has. Three suffice: a skill has a
// prior and a likelihood factor, a player performance a likelihood factor
// and one sum factor, a team performance one sum factor of which it is the
// total and up to two difference sums of which it is a term, a performance
// difference one sum factor and one result factor.
const maxPorts = 3

// Port of the skill variable: it receives the skill prior on portPrior and
// the message of the likelihood factor on portSkillLikelihood.
const (
	// portPrior receives the skill prior widened by the dynamics.
	portPrior = 0
	// portSkillLikelihood receives the likelihood message to the skill.
	portSkillLikelihood = 1
)

// Ports of a player performance variable: it receives the message of the
// likelihood factor on portPerfLikelihood and the message of the sum factor
// of its team on the term port its index in that factor selects.
const (
	// portPerfLikelihood receives the likelihood message to the performance.
	portPerfLikelihood = 0
)

// Ports of a performance difference variable: it receives the message of the
// sum factor forming it on portTotal and the message of the factor folding
// in the match result on portTruncate.
const (
	// portTotal receives the message of the sum factor whose total the node
	// is: the team performance of a team, or a performance difference.
	portTotal = 0
	// portTruncate receives the message of the result factor.
	portTruncate = 1
)

// Ports on which a node receives the message of a sum factor of which it is
// a term, chosen by the index of the node in that factor: a team performance
// is the first term of the difference with the next team and the second
// term of the difference with the previous team, so three or more teams
// need both ports on the teams in the middle of the ranking.
const (
	// portTermFirst receives the message of a sum factor in which the node
	// has index 0.
	portTermFirst = 1
	// portTermSecond receives the message of a sum factor in which the node
	// has an index greater than 0.
	portTermSecond = 2
)

// termPort returns the port on which the term with the given index in a sum
// factor receives the message of that factor.
func termPort(index int) int {
	if index == 0 {
		return portTermFirst
	}

	return portTermSecond
}

// node is one variable of the factor graph: its current marginal and the
// messages it received on each of its ports.
type node struct {
	marginal gaussian
	ports    [maxPorts]gaussian
}

// set replaces the marginal with value and returns the change: the larger of
// the absolute change in tau and the square root of the absolute change in
// pi, and zero when either precision is infinite.
func (n *node) set(value gaussian) float64 {
	delta := 0.0
	if !math.IsInf(n.marginal.pi, 0) && !math.IsInf(value.pi, 0) {
		delta = math.Max(math.Abs(n.marginal.tau-value.tau), math.Sqrt(math.Abs(n.marginal.pi-value.pi)))
	}

	n.marginal = value

	return delta
}

// updateMessage replaces the message on the port and sets the marginal to the
// marginal divided by the old message, times the new one. It returns the
// change of the marginal.
func (n *node) updateMessage(port int, msg gaussian) float64 {
	old := n.ports[port]
	n.ports[port] = msg

	return n.set(n.marginal.div(old).mul(msg))
}

// updateValue sets the port's message to the value times the old message
// divided by the marginal, and the marginal to the value. It returns the
// change of the marginal.
func (n *node) updateValue(port int, value gaussian) float64 {
	old := n.ports[port]
	n.ports[port] = value.mul(old).div(n.marginal)

	return n.set(value)
}

// priorDown sends the skill prior with mean mu and deviation sigma, widened
// by the dynamics tau so that its deviation is sqrt(sigma^2 + tau^2), into
// the skill node as the value of its portPrior.
func priorDown(skill *node, mu, sigma, tau float64) float64 {
	squared := sigma*sigma + tau*tau

	return skill.updateValue(portPrior, newGaussian(mu, math.Sqrt(squared)))
}

// likelihoodDown sends the message of the likelihood factor from the skill
// node, read on portSkillLikelihood, to the performance node, written on
// its portPerfLikelihood: the skill marginal without the message the factor
// previously sent it, shrunk by a = 1 / (1 + betaSquared * msg.pi).
func likelihoodDown(skill, perf *node, betaSquared float64) float64 {
	msg := skill.marginal.div(skill.ports[portSkillLikelihood])

	return perf.updateMessage(portPerfLikelihood, shrink(msg, betaSquared))
}

// likelihoodUp sends the message of the likelihood factor from the
// performance node, read on portPerfLikelihood, to the skill node, written
// on its portSkillLikelihood: the performance marginal without the message the
// factor previously sent it, shrunk by a = 1 / (1 + betaSquared * msg.pi).
func likelihoodUp(skill, perf *node, betaSquared float64) float64 {
	msg := perf.marginal.div(perf.ports[portPerfLikelihood])

	return skill.updateMessage(portSkillLikelihood, shrink(msg, betaSquared))
}

// shrink returns msg with precision and tau multiplied by
// a = 1 / (1 + betaSquared * msg.pi).
func shrink(msg gaussian, betaSquared float64) gaussian {
	a := 1 / (1 + betaSquared*msg.pi)

	return gaussian{pi: a * msg.pi, tau: a * msg.tau}
}

// sumDown sends the message of the sum factor to its total node, written on
// portTotal. Each term is read on the port its index selects as its marginal
// divided by the message the factor previously sent it; the message has
// inverse precision sum(coeffs[i]^2 / term_i.pi) and mean
// sum(coeffs[i] * term_i.mu), infinite inverse precision when a term has
// zero precision.
func sumDown(total *node, terms []*node, coeffs []float64) {
	msgs := make([]gaussian, len(terms))
	for i, term := range terms {
		msgs[i] = term.marginal.div(term.ports[termPort(i)])
	}

	total.updateMessage(portTotal, weightedSum(msgs, coeffs))
}

// sumUp sends the message of the sum factor to the term with the given
// index, written on the port that index selects, from the total node read on
// portTotal and the other terms read on the ports their indices select,
// each as its marginal divided by the message the factor previously sent
// it. The coefficients are 1 / coeffs[index] at index and
// -coeffs[j] / coeffs[index] elsewhere, all zero when coeffs[index] is zero.
func sumUp(total *node, terms []*node, coeffs []float64, index int) {
	scaled := make([]float64, len(coeffs))
	for j, c := range coeffs {
		scaled[j] = scaledCoeff(c, coeffs[index], j == index)
	}

	msgs := make([]gaussian, len(terms))
	for j, term := range terms {
		msgs[j] = term.marginal.div(term.ports[termPort(j)])
	}

	msgs[index] = total.marginal.div(total.ports[portTotal])

	terms[index].updateMessage(termPort(index), weightedSum(msgs, scaled))
}

// scaledCoeff returns the coefficient of the message to the term whose own
// coefficient is the divisor: 1 / divisor when atTerm, else -coeff / divisor,
// and zero when the divisor is zero.
func scaledCoeff(coeff, divisor float64, atTerm bool) float64 {
	if divisor == 0 {
		return 0
	}

	if atTerm {
		return 1 / divisor
	}

	return -coeff / divisor
}

// weightedSum returns the gaussian with inverse precision sum(c_i^2 / m_i.pi)
// and mean sum(c_i * m_i.mu), the non-informative gaussian when the inverse
// precision is infinite.
func weightedSum(msgs []gaussian, coeffs []float64) gaussian {
	piInv, mean := 0.0, 0.0
	for i, msg := range msgs {
		mean += coeffs[i] * msg.mu()
		if !math.IsInf(piInv, 0) {
			if msg.pi == 0 {
				piInv = math.Inf(1)
			} else {
				piInv += coeffs[i] * coeffs[i] / msg.pi
			}
		}
	}

	pi := 1 / piInv

	return gaussian{pi: pi, tau: pi * mean}
}

// truncateUp folds the match result into the difference node, whose message
// of this factor is read on portTruncate: it divides the marginal by that
// message, standardizes it and sets the node's value on portTruncate to
// precision div.pi / (1 - w) and tau (div.tau + sqrt(div.pi) * v) / (1 - w),
// with v and w those of a decided match or, when tie is true, of a tie,
// evaluated at the standardized difference and at margin times sqrt(div.pi).
// It returns the change of the marginal, or an error wrapping ErrFloatingPoint
// when the match cannot be standardized that way or the W function fails.
func truncateUp(diff *node, margin float64, tie bool) (float64, error) {
	div := diff.marginal.div(diff.ports[portTruncate])
	sqrtPi := math.Sqrt(div.pi)

	v, w, err := truncateFactors(div, sqrtPi, margin, tie)
	if err != nil {
		return 0, err
	}

	denom := 1 - w
	value := gaussian{pi: div.pi / denom, tau: (div.tau + sqrtPi*v) / denom}

	return diff.updateValue(portTruncate, value), nil
}

// truncateFactors returns V and W of the match result for a performance
// difference whose message is div, with sqrtPi the square root of its
// precision, at draw margin margin: of a tie when tie is true and of a decided
// match otherwise. A standardized difference or draw margin that is not finite
// is an error wrapping ErrFloatingPoint that names the standard deviation of
// the difference, and so is the error of the W function.
func truncateFactors(div gaussian, sqrtPi, margin float64, tie bool) (float64, float64, error) {
	std, scaled := div.tau/sqrtPi, margin*sqrtPi
	if !mathx.Finite(std) {
		return 0, 0, errorcontext.Of(ErrFloatingPoint,
			"the standardized difference of the match is not finite for sigma %v", div.sigma())
	}

	if !mathx.Finite(scaled) {
		return 0, 0, errorcontext.Of(ErrFloatingPoint,
			"the draw margin of the match is not finite for sigma %v", div.sigma())
	}

	if tie {
		v := vDraw(std, scaled)
		w, err := wDraw(std, scaled)

		return v, w, err
	}

	v := vWin(std, scaled)
	w, err := wWin(std, scaled)

	return v, w, err
}
