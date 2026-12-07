// This file holds the iteration that finds the most probable ratings over the whole history: the tridiagonal system per competitor, its solution, the deviations and the log-likelihood.

package whr

import (
	"math"
	"slices"

	fitting "github.com/larsartmann/go-rating/internal/fit"
)

const (
	// hessianEpsilon is added to every diagonal element of the Hessian, as
	// the reference implementation does (the paper uses 0.001).
	hessianEpsilon = 1.0
	// eloBase and eloScaleSpan define the Elo scale: base 10, and 400 points
	// for a tenfold ratio of gammas.
	eloBase      = 10.0
	eloScaleSpan = 400.0
	// noNode marks the end of a competitor's chain of nodes.
	noNode = -1
	// taylorLimit is the square of the argument below which expApprox uses
	// its second-order Taylor polynomial.
	taylorLimit = 0.25
	// halfLink is the Hessian of a link at equal ratings, relative to its
	// number of virtual games.
	halfLink = 0.5
	// evenGameProbability is the winner's probability of a game between
	// equal ratings; evenLinkProduct is p·(1-p) of a link between them.
	evenGameProbability = 0.5
	evenLinkProduct     = 0.25
)

// opponent is one game of a node, seen from that node's competitor.
type opponent struct {
	node int  // the node of the other competitor, of the same day
	won  bool // whether this node's competitor won
}

// node is one competitor's rating on one day they played.
type node struct {
	day      int
	next     int // the competitor's next node, or noNode
	gamma    float64
	wins     float64
	games    []opponent // the games of that day
	variance float64    // of the natural rating, filled by computeVariances
}

// model is the whole history: every node of every competitor.
type model struct {
	nodes      []node   // every node of every competitor
	firstNodes []int    // first node of each competitor, in competitor order
	priorWins  float64  // virtual wins and losses against rating zero on a first day
	results    [][2]int // winner's and loser's node per game
	link       float64  // link strength: virtual games of a link between consecutive days
	drift      float64  // w squared, the variance the natural rating gains per day, in natural points
}

// system is one competitor's tridiagonal system after the forward
// elimination of the LU decomposition.
type system struct {
	diagonal []float64 // d: the eliminated diagonal
	hessian  []float64 // h: the diagonal without the links
	gradient []float64 // G: the eliminated gradient
	link     []float64 // b: off-diagonal between a node and the next one
	step     []float64 // solution of the system
}

// buildModel gives every competitor one node per day they played, in
// non-decreasing day order and with gamma starting at 1, and joins every
// game to its two nodes. The games must be sorted as orderedGames does.
func buildModel[K comparable](games []storedGame[K], competitors []K) *model {
	history := newModel(len(games), len(competitors))
	positions := fitting.Positions(competitors)
	last := history.lastNodes()

	for _, game := range games {
		winner := history.nodeOf(last, positions[game.winner], game.day)
		loser := history.nodeOf(last, positions[game.loser], game.day)
		history.nodes[winner].games = append(history.nodes[winner].games, opponent{node: loser, won: true})
		history.nodes[loser].games = append(history.nodes[loser].games, opponent{node: winner, won: false})
		history.nodes[winner].wins++
		history.results = append(history.results, [2]int{winner, loser})
	}

	return history
}

// newModel returns a model without nodes, with room for the games and with
// every competitor without a first node.
func newModel(gameCount, competitorCount int) *model {
	history := &model{
		nodes:      make([]node, 0, gameCount*2),
		firstNodes: make([]int, competitorCount),
		priorWins:  0,
		results:    make([][2]int, 0, gameCount),
		link:       0,
		drift:      0,
	}

	for position := range history.firstNodes {
		history.firstNodes[position] = noNode
	}

	return history
}

// lastNodes returns, for every competitor, the last node of their chain so
// far: none at the beginning.
func (m *model) lastNodes() []int {
	last := make([]int, len(m.firstNodes))
	for position := range last {
		last[position] = noNode
	}

	return last
}

// nodeOf returns the node of the competitor at position on day: their last
// node when it falls on that day, otherwise a new one appended to their
// chain. last holds the last node of every competitor.
func (m *model) nodeOf(last []int, position, day int) int {
	if last[position] != noNode && m.nodes[last[position]].day == day {
		return last[position]
	}

	idx := len(m.nodes)
	m.nodes = append(m.nodes, node{day: day, next: noNode, gamma: 1, wins: 0, games: nil, variance: 0})

	if last[position] == noNode {
		m.firstNodes[position] = idx
	} else {
		m.nodes[last[position]].next = idx
	}

	last[position] = idx

	return idx
}

// chain returns the nodes of the competitor whose first node is first, in
// ascending day order.
func (m *model) chain(first int) []int {
	var nodes []int
	for idx := first; idx != noNode; idx = m.nodes[idx].next {
		nodes = append(nodes, idx)
	}

	return nodes
}

// newSystem builds one competitor's system: the Hessian and the gradient of
// every node, with the forward elimination of the LU decomposition done.
func (m *model) newSystem(chain []int) system {
	count := len(chain)
	sys := system{
		diagonal: make([]float64, count),
		hessian:  make([]float64, count),
		gradient: make([]float64, count),
		link:     make([]float64, count),
		step:     make([]float64, count),
	}

	for i, idx := range chain {
		current := &m.nodes[idx]
		if i == 0 { // the prior against rating zero on the first day
			div := 1 / (current.gamma + 1)
			sys.gradient[i] = m.priorWins * (1 - 2*current.gamma*div)
			sys.hessian[i] = -2 * m.priorWins * current.gamma * div * div
			sys.diagonal[i] = sys.hessian[i]
		}

		var gamesSum, curvature float64

		for _, game := range current.games {
			opponentGamma := m.nodes[game.node].gamma
			inv := 1 / (current.gamma + opponentGamma)
			gamesSum += inv
			curvature += opponentGamma * inv * inv
		}

		sys.diagonal[i] -= curvature*current.gamma + hessianEpsilon
		sys.hessian[i] -= curvature*current.gamma + hessianEpsilon
		sys.gradient[i] += current.wins - current.gamma*gamesSum

		if i == count-1 {
			break
		}

		next := i + 1
		nextGamma := m.nodes[chain[next]].gamma
		virtualGames := m.link / float64(m.nodes[chain[next]].day-current.day)
		sys.link[i] = virtualGames * halfLink
		sys.diagonal[i] -= sys.link[i]
		sys.hessian[i] -= sys.link[i]
		linkGradient := (nextGamma - current.gamma) / current.gamma * virtualGames * halfLink
		sys.gradient[i] += linkGradient

		elimination := sys.link[i] / sys.diagonal[i]
		sys.diagonal[next] = -sys.link[i] - elimination*sys.link[i]
		sys.hessian[next] = -sys.link[i]
		sys.gradient[next] = -linkGradient - elimination*sys.gradient[i]
	}

	return sys
}

// expApprox is the reference implementation's exponential: the second-order
// Taylor polynomial for small arguments, exp otherwise.
func expApprox(x float64) float64 {
	if square := x * x; square < taylorLimit {
		return 1 + x + square*halfLink
	}

	return math.Exp(x)
}

// solve completes the back substitution of the LU decomposition: the Newton
// step in natural rating, stored in step.
func (sys *system) solve() {
	last := len(sys.diagonal) - 1

	sys.step[last] = sys.gradient[last] / sys.diagonal[last]
	for i := last - 1; i >= 0; i-- {
		sys.step[i] = (sys.gradient[i] - sys.link[i]*sys.step[i+1]) / sys.diagonal[i]
	}
}

// iterate runs the passes over all competitors, from the last registered to
// the first, each one Newton step over all of that competitor's nodes.
func (m *model) iterate(iterations int) {
	for range iterations {
		for _, first := range slices.Backward(m.firstNodes) {
			chain := m.chain(first)
			sys := m.newSystem(chain)
			sys.solve()

			for i, idx := range chain {
				m.nodes[idx].gamma *= expApprox(-sys.step[i])
			}
		}
	}
}

// computeVariances applies the reference's ComputeVariance to every node:
// the diagonal of minus the inverse Hessian, opponents fixed.
func (m *model) computeVariances() {
	for _, first := range m.firstNodes {
		chain := m.chain(first)
		sys := m.newSystem(chain)
		m.variances(chain, sys)
	}
}

// variances fills the variance of every node of the chain from the system.
func (m *model) variances(chain []int, sys system) {
	last := len(chain) - 1

	dPrimeNext := sys.hessian[last]

	m.nodes[chain[last]].variance = -1 / sys.diagonal[last]
	for i := last - 1; i >= 0; i-- {
		square := sys.link[i] * sys.link[i]
		dPrime := sys.hessian[i] - square/dPrimeNext
		m.nodes[chain[i]].variance = dPrimeNext / (square - sys.diagonal[i]*dPrimeNext)
		dPrimeNext = dPrime
	}
}

// logLikelihood returns the log-likelihood of the games and the links minus
// its value with every gamma equal to 1.
func (m *model) logLikelihood() float64 {
	result := 0.0

	for _, game := range m.results {
		winner, loser := m.nodes[game[0]].gamma, m.nodes[game[1]].gamma
		result += math.Log(winner/(winner+loser)) - math.Log(evenGameProbability)
	}

	for _, first := range m.firstNodes {
		for idx := first; m.nodes[idx].next != noNode; idx = m.nodes[idx].next {
			earlier, later := &m.nodes[idx], &m.nodes[m.nodes[idx].next]
			virtualGames := m.link / float64(later.day-earlier.day)
			p := earlier.gamma / (later.gamma + earlier.gamma)
			result += virtualGames * (math.Log(p*(1-p)) - math.Log(evenLinkProduct))
		}
	}

	return result
}

// configure stores the settings every system of the model is built with.
func (m *model) configure(config settings) {
	m.link = config.linkStrength()
	m.drift = config.drift / (eloPerNatural * eloPerNatural)
	m.priorWins = config.priorWins
}
