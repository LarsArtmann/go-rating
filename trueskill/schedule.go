package trueskill

import (
	"fmt"
	"math"

	"github.com/larsartmann/go-rating/internal/mathx"
)

const (
	// delta is the convergence tolerance of the schedule and the smallest
	// participation weight a member can have.
	delta = 0.0001
	// maxIterations is the greatest number of sweeps over the performance
	// differences the schedule runs.
	maxIterations = 10
	// leastTeams is the smallest number of teams a game can have.
	leastTeams = 2
	// fullParticipation is the weight of a member of a team without weights.
	fullParticipation = 1.0
	// earlierTerm is the coefficient of the earlier team in a difference.
	earlierTerm = 1.0
	// laterTerm is the coefficient of the later team in a difference.
	laterTerm = -1.0
	// earlierIndex and laterIndex are the indices of the earlier and the
	// later team in a difference factor.
	earlierIndex, laterIndex = 0, 1
	// probabilityRange and probabilityHalves turn a draw probability into the
	// upper tail probability of its margin.
	probabilityRange, probabilityHalves = 1.0, 2.0
)

// Skill is a TrueSkill rating: the mean and standard deviation of a
// competitor's skill.
type Skill struct {
	Mu    float64 `json:"mu"`
	Sigma float64 `json:"sigma"`
}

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

// runSchedule runs the TrueSkill message-passing schedule for teams given in
// ascending rank order and returns every member's posterior skill in the same
// team and member order. ranks[i] is team i's rank, weights[i][j] is the
// participation of member j of team i.
func runSchedule(in scheduleInput, teams [][]Skill, ranks []int, weights [][]float64) ([][]Skill, error) {
	m, err := buildMatch(teams, ranks)
	if err != nil {
		return nil, err
	}

	if err := m.setParticipation(weights); err != nil {
		return nil, err
	}

	downwardPass(m, in, teams)
	buildDifferences(m, in)

	if err := iterate(m); err != nil {
		return nil, err
	}

	finalUpward(m, in)

	return posterior(m), nil
}

// buildMatch creates the nodes of the game and checks that a non-nil ranks
// slice matches the teams; a nil one means that no pair of teams tied.
func buildMatch(teams [][]Skill, ranks []int) (*match, error) {
	if len(teams) < leastTeams {
		return nil, fmt.Errorf("trueskill: a game needs at least %d teams, got %d", leastTeams, len(teams))
	}

	if ranks != nil && len(ranks) != len(teams) {
		return nil, fmt.Errorf("trueskill: got %d ranks for %d teams", len(ranks), len(teams))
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
		teams: make([]*node, teamCount), diffs: make([]*node, teamCount-1),
		starts: make([]int, teamCount+1), weights: make([][]float64, teamCount),
		margins: make([]float64, teamCount-1), ties: make([]bool, teamCount-1),
	}
	for i := range m.teams {
		m.teams[i] = &node{}
	}

	for x := range m.diffs {
		m.diffs[x] = &node{}
	}

	return m
}

// addTeam appends a skill and a performance node for every member of team i
// and checks that every prior is finite with a positive deviation.
func (m *match) addTeam(i int, team []Skill) error {
	for j, skill := range team {
		if !(skill.Sigma > 0) || math.IsNaN(skill.Mu) {
			return fmt.Errorf("trueskill: member %d of team %d has an invalid prior %.4g ± %.4g",
				j, i, skill.Mu, skill.Sigma)
		}

		m.skills = append(m.skills, &node{})
		m.perfs = append(m.perfs, &node{})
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
		return nil, fmt.Errorf("trueskill: team %d with %d members has a weight row of length %d",
			i, members, len(weights[i]))
	}

	for j, weight := range weights[i] {
		w[j] = math.Max(delta, weight)
	}

	return w, nil
}

// downwardPass sends the priors, the likelihoods and the team performances.
func downwardPass(m *match, in scheduleInput, teams [][]Skill) {
	betaSquared := in.beta * in.beta

	for i, team := range teams {
		for j, skill := range team {
			k := m.starts[i] + j
			priorDown(m.skills[k], skill.Mu, skill.Sigma, in.tau)
			likelihoodDown(m.skills[k], m.perfs[k], betaSquared)
		}

		sumDown(m.teams[i], m.members(i), m.weights[i])
	}
}

// buildDifferences sends the team performances into the difference nodes.
func buildDifferences(m *match, in scheduleInput) {
	for x, diff := range m.diffs {
		size := float64(m.starts[x+2] - m.starts[x])
		m.margins[x] = drawMargin(in.drawProbability, size, in.beta)
		sumDown(diff, m.pair(x), []float64{earlierTerm, laterTerm})
	}
}

// drawMargin is the performance difference within which size members draw.
func drawMargin(probability, size, beta float64) float64 {
	upper := (probability + probabilityRange) / probabilityHalves

	return mathx.NormalCDFInverse(upper) * math.Sqrt(size) * beta
}

// iterate sweeps the differences until the largest change of a sweep is at
// most delta, at most maxIterations times.
func iterate(m *match) error {
	for range maxIterations {
		var (
			largest, backwards float64
			err                error
		)
		if len(m.diffs) == 1 {
			largest, err = m.stepSingle()
		} else if largest, err = m.stepForward(); err == nil {
			backwards, err = m.stepBackward()
			largest = math.Max(largest, backwards)
		}

		if err != nil {
			return err
		}

		if largest <= delta {
			return nil
		}
	}

	return nil
}

// pair returns the team performances forming difference x.
func (m *match) pair(x int) []*node {
	return []*node{m.teams[x], m.teams[x+1]}
}

// members returns the performance nodes of team i.
func (m *match) members(i int) []*node {
	return m.perfs[m.starts[i]:m.starts[i+1]]
}

// fold sends the difference sum and folds in the result of pair x, returning
// the change of the difference node.
func (m *match) fold(x int) (float64, error) {
	sumDown(m.diffs[x], m.pair(x), []float64{earlierTerm, laterTerm})

	change, err := truncateUp(m.diffs[x], m.ties[x], m.margins[x])
	if err != nil {
		return 0, fmt.Errorf("trueskill: folding in the result of the teams %d and %d: %w", x, x+1, err)
	}

	return change, nil
}

// stepSingle runs one sweep for a game of two teams, which has one difference.
func (m *match) stepSingle() (float64, error) {
	return m.fold(0)
}

// stepForward sweeps left to right, sending every difference towards its
// later team, and returns the largest change of the sweep.
func (m *match) stepForward() (float64, error) {
	largest := 0.0

	for x := 0; x+1 < len(m.diffs); x++ {
		change, err := m.fold(x)
		if err != nil {
			return 0, err
		}

		sumUp(m.diffs[x], m.pair(x), []float64{earlierTerm, laterTerm}, laterIndex)

		largest = math.Max(largest, change)
	}

	return largest, nil
}

// stepBackward sweeps right to left over every difference except the first,
// sending each towards its earlier team, and returns the largest change.
func (m *match) stepBackward() (float64, error) {
	largest := 0.0

	for x := len(m.diffs) - 1; x > 0; x-- {
		change, err := m.fold(x)
		if err != nil {
			return 0, err
		}

		sumUp(m.diffs[x], m.pair(x), []float64{earlierTerm, laterTerm}, earlierIndex)

		largest = math.Max(largest, change)
	}

	return largest, nil
}

// finalUpward sends the differences to the outer teams, the team performances
// to the members and the performances to the skills.
func finalUpward(m *match, in scheduleInput) {
	last := len(m.diffs) - 1
	coeffs := []float64{earlierTerm, laterTerm}
	sumUp(m.diffs[0], m.pair(0), coeffs, earlierIndex)
	sumUp(m.diffs[last], m.pair(last), coeffs, laterIndex)

	betaSquared := in.beta * in.beta

	for i, team := range m.teams {
		for j := range m.weights[i] {
			sumUp(team, m.members(i), m.weights[i], j)
		}
	}

	for k := range m.skills {
		likelihoodUp(m.skills[k], m.perfs[k], betaSquared)
	}
}

// posterior returns all members' skills in team and member order.
func posterior(m *match) [][]Skill {
	out := make([][]Skill, len(m.teams))
	for i := range out {
		out[i] = make([]Skill, 0, m.starts[i+1]-m.starts[i])
		for k := m.starts[i]; k < m.starts[i+1]; k++ {
			out[i] = append(out[i], Skill{Mu: m.skills[k].marginal.mu(), Sigma: m.skills[k].marginal.sigma()})
		}
	}

	return out
}
