// This file builds the factor graph of one match: its sides, their members and the differences between adjacent sides.

package trueskill

import (
	"math"
)

// scheduleInput holds what the message-passing schedule needs from a system.
type scheduleInput struct {
	beta            float64
	tau             float64
	drawProbability float64
}

// team is one team of a match in rank order: the prior skills of its members
// in input order, its rank and its row of Weights, which is nil when every
// member plays in full.
type team struct {
	skills  []Skill
	rank    int
	weights []float64
}

// member is one competitor of a side: the prior the graph starts from, the
// competitor's skill and performance nodes and the competitor's participation.
type member struct {
	prior  Skill
	skill  *node
	perf   *node
	weight float64
}

// side is one team of a match in rank order: the node of its team performance
// and its members in input order.
type side struct {
	total   *node
	members []member
}

// difference is what the match says about two adjacent sides in rank order:
// the node of the difference of their performances, the margin within which
// they drew and whether they did.
type difference struct {
	node   *node
	margin float64
	tie    bool
}

// match is the factor graph of one game: its sides and the differences
// between them.
type match struct {
	sides   []side
	between []difference
}

// buildMatch creates the nodes of the game from its teams in rank order. Two
// adjacent teams tie when their ranks are equal.
func buildMatch(input scheduleInput, teams []team) *match {
	m := &match{
		sides:   make([]side, len(teams)),
		between: make([]difference, max(len(teams)-1, 0)),
	}
	for i, from := range teams {
		m.sides[i] = newSide(from)
	}

	for x := range m.between {
		tie := teams[x].rank == teams[x+1].rank
		m.between[x] = newDifference(input, m.sides[x], m.sides[x+1], tie)
	}

	return m
}

// newDifference returns the difference between two adjacent sides: its node,
// the margin within which a match of their members draws, and whether they
// drew.
func newDifference(input scheduleInput, earlier, later side, tie bool) difference {
	size := float64(len(earlier.members) + len(later.members))

	return difference{node: newNode(), margin: drawMargin(input.drawProbability, size, input.beta), tie: tie}
}

// newSide returns a side with a non-informative node for the team performance
// and for the skill and the performance of every member, who plays as much as
// the team's row of Weights says and in full when the row is nil.
func newSide(from team) side {
	built := side{total: newNode(), members: make([]member, len(from.skills))}
	for j, prior := range from.skills {
		built.members[j] = member{
			prior: prior, skill: newNode(), perf: newNode(), weight: participation(from.weights, j),
		}
	}

	return built
}

// participation returns how much of the match member j of a team plays: the
// member's weight, raised to delta below it. A nil row means that every
// member plays in full.
func participation(weights []float64, member int) float64 {
	if weights == nil {
		return fullParticipation
	}

	return math.Max(delta, weights[member])
}

// newNode returns a non-informative node: a flat marginal and no message at
// any port.
func newNode() *node {
	return &node{marginal: gaussian{pi: 0, tau: 0}, ports: [maxPorts]gaussian{}}
}

// performances returns the performance nodes of the members, in member order.
func (s *side) performances() []*node {
	perfs := make([]*node, len(s.members))
	for j := range s.members {
		perfs[j] = s.members[j].perf
	}

	return perfs
}

// participations returns how much of the match every member plays, in member
// order.
func (s *side) participations() []float64 {
	weights := make([]float64, len(s.members))
	for j := range s.members {
		weights[j] = s.members[j].weight
	}

	return weights
}

// sendDown sends every member's prior and likelihood down the graph and the
// performances into the team performance.
func (s *side) sendDown(tau, betaSquared float64) {
	for j := range s.members {
		priorDown(s.members[j].skill, s.members[j].prior.Mu, s.members[j].prior.Sigma, tau)
		likelihoodDown(s.members[j].skill, s.members[j].perf, betaSquared)
	}

	sumDown(s.total, s.performances(), s.participations())
}

// sendUp sends the team performance to every member and the performances to
// the skills.
func (s *side) sendUp(betaSquared float64) {
	perfs, weights := s.performances(), s.participations()

	for j := range s.members {
		sumUp(s.total, perfs, weights, j)
	}

	for j := range s.members {
		likelihoodUp(s.members[j].skill, s.members[j].perf, betaSquared)
	}
}
