// This file holds how one competitor's system is filled, term by term: the empty system, the prior on a first day, the games of a day and the link to the next day with its elimination step.

package whr

// emptySystem returns the system of a competitor with count nodes, every
// entry zero.
func emptySystem(count int) system {
	return system{
		diagonal: make([]float64, count),
		hessian:  make([]float64, count),
		gradient: make([]float64, count),
		link:     make([]float64, count),
		step:     make([]float64, count),
	}
}

// addPrior adds the prior of a competitor's first node to the first row:
// priorWins virtual wins and as many virtual losses against rating zero, for
// a node of the given gamma.
func (sys *system) addPrior(priorWins, gamma float64) {
	div := 1 / (gamma + 1)
	sys.gradient[0] = priorWins * (1 - 2*gamma*div)
	sys.hessian[0] = -2 * priorWins * gamma * div * div
	sys.diagonal[0] = sys.hessian[0]
}

// gameTerms returns, over the games of the node, the sum of the inverse of
// the sum of the two gammas and the sum of the opponent's gamma times the
// square of that inverse.
func (m *model) gameTerms(n *node) (float64, float64) {
	var gamesSum, curvature float64

	for _, game := range n.games {
		opponentGamma := m.nodes[game.node].gamma
		inv := 1 / (n.gamma + opponentGamma)
		gamesSum += inv
		curvature += opponentGamma * inv * inv
	}

	return gamesSum, curvature
}

// addGames adds the terms of the games of the node to row i from the two
// sums gameTerms returns: both diagonals lose curvature times the node's
// gamma plus the Hessian epsilon, and the gradient gains the wins minus the
// node's gamma times gamesSum.
func (sys *system) addGames(i int, n *node, gamesSum, curvature float64) {
	sys.diagonal[i] -= curvature*n.gamma + hessianEpsilon
	sys.hessian[i] -= curvature*n.gamma + hessianEpsilon
	sys.gradient[i] += n.wins - n.gamma*gamesSum
}

// addLink adds the link of virtualGames virtual games between the node of
// row i, of gamma, and the node of the next row, of nextGamma, to both rows,
// then eliminates row i from the next row: the forward elimination of the LU
// decomposition.
func (sys *system) addLink(i int, virtualGames, gamma, nextGamma float64) {
	sys.link[i] = virtualGames * halfLink
	sys.diagonal[i] -= sys.link[i]
	sys.hessian[i] -= sys.link[i]
	linkGradient := (nextGamma - gamma) / gamma * virtualGames * halfLink
	sys.gradient[i] += linkGradient

	elimination := sys.link[i] / sys.diagonal[i]
	next := i + 1
	sys.diagonal[next] = -sys.link[i] - elimination*sys.link[i]
	sys.hessian[next] = -sys.link[i]
	sys.gradient[next] = -linkGradient - elimination*sys.gradient[i]
}
