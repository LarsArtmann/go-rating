// This file builds the factor graph of one match: its teams, their ranks and each member's participation.

package trueskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// scheduleInput holds what the message-passing schedule needs from a system.
type scheduleInput struct {
	beta            float64
	tau             float64
	drawProbability float64
}

// match is the factor graph of one game: the skill, performance, team
// performance and difference nodes of its layers.
type match struct {
	skills  []*node
	perfs   []*node
	teams   []*node
	diffs   []*node
	starts  []int // starts[i] is the index of the first member of team i.
	weights [][]float64
	margins []float64
	ties    []bool
}

// buildMatch creates the nodes of the game and checks that a non-nil ranks
// slice matches the teams; a nil one means that no pair of teams tied.
func buildMatch(teams [][]Skill, ranks []int) (*match, error) {
	if len(teams) < leastTeams {
		return nil, errorcontext.Of(rating.ErrTooFewSides, "the match has %s, it needs at least two",
			errorcontext.Count(len(teams), "team"))
	}

	if ranks != nil && len(ranks) != len(teams) {
		return nil, errorcontext.Of(rating.ErrRankCount, "Ranks has %s for %s, but every team needs one",
			errorcontext.Count(len(ranks), "entry"), errorcontext.Count(len(teams), "team"))
	}

	m := newMatch(len(teams))
	for i, team := range teams {
		if err := m.addTeam(i, team); err != nil {
			return nil, err
		}
	}

	for x := range m.diffs {
		m.ties[x] = len(ranks) != 0 && ranks[x] == ranks[x+1]
	}

	return m, nil
}

// newMatch returns the nodes of a game of teamCount teams, every one of them
// a non-informative gaussian.
func newMatch(teamCount int) *match {
	m := &match{
		skills: make([]*node, 0, teamCount), perfs: make([]*node, 0, teamCount),
		teams: make([]*node, teamCount), diffs: make([]*node, teamCount-1),
		starts: make([]int, teamCount+1), weights: make([][]float64, teamCount),
		margins: make([]float64, teamCount-1), ties: make([]bool, teamCount-1),
	}
	for i := range m.teams {
		m.teams[i] = newNode()
	}

	for x := range m.diffs {
		m.diffs[x] = newNode()
	}

	return m
}

// newNode returns a non-informative node: a flat marginal and no message at
// any port.
func newNode() *node {
	return &node{marginal: gaussian{pi: 0, tau: 0}, ports: [maxPorts]gaussian{}}
}

// addTeam appends a skill and a performance node for every member of team i
// and checks that every prior is finite with a positive deviation.
func (m *match) addTeam(i int, team []Skill) error {
	for j, skill := range team {
		if !(skill.Sigma > 0) || math.IsNaN(skill.Mu) {
			return errorcontext.Of(
				ErrInvalidOption,
				"member %d of team %d has mean %v and deviation %v, the mean must not be NaN and the deviation must be positive",
				j,
				i,
				skill.Mu,
				skill.Sigma,
			)
		}

		m.skills = append(m.skills, newNode())
		m.perfs = append(m.perfs, newNode())
	}

	m.starts[i+1] = len(m.perfs)

	return nil
}

// setParticipation stores the participation of the members of every team.
func (m *match) setParticipation(weights [][]float64) error {
	for i := range m.teams {
		w, err := participation(weights, i, m.starts[i+1]-m.starts[i])
		if err != nil {
			return err
		}

		m.weights[i] = w
	}

	return nil
}

// participation returns the weights of team i, raised to delta where they are
// below it; nil weights or a nil row mean that every member participates fully.
func participation(weights [][]float64, i, members int) ([]float64, error) {
	w := make([]float64, members)
	for j := range w {
		w[j] = fullParticipation
	}

	if weights == nil || weights[i] == nil {
		return w, nil
	}

	if len(weights[i]) != members {
		return nil, errorcontext.Of(rating.ErrWeightCount, "team %d has %s in its row of Weights, but it has %s",
			i, errorcontext.Count(len(weights[i]), "weight"), errorcontext.Count(members, "member"))
	}

	for j, weight := range weights[i] {
		w[j] = math.Max(delta, weight)
	}

	return w, nil
}
