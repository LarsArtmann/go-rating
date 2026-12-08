package trueskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errorcontext"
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

// runSchedule runs the TrueSkill message-passing schedule for teams given in
// ascending rank order and returns every member's posterior skill in the same
// team and member order. ranks[i] is team i's rank, weights[i][j] is the
// participation of member j of team i.
func runSchedule(input scheduleInput, teams [][]Skill, ranks []int, weights [][]float64) ([][]Skill, error) {
	m, err := buildMatch(teams, ranks)
	if err != nil {
		return nil, err
	}

	if err := m.setParticipation(weights); err != nil {
		return nil, err
	}

	downwardPass(m, input, teams)
	buildDifferences(m, input)

	if err := iterate(m); err != nil {
		return nil, err
	}

	finalUpward(m, input)

	return posterior(m), nil
}

// downwardPass sends the priors, the likelihoods and the team performances.
func downwardPass(m *match, input scheduleInput, teams [][]Skill) {
	betaSquared := input.beta * input.beta

	for i, team := range teams {
		for j, skill := range team {
			k := m.starts[i] + j
			priorDown(m.skills[k], skill.Mu, skill.Sigma, input.tau)
			likelihoodDown(m.skills[k], m.perfs[k], betaSquared)
		}

		sumDown(m.teams[i], m.members(i), m.weights[i])
	}
}

// buildDifferences sends the team performances into the difference nodes.
func buildDifferences(m *match, input scheduleInput) {
	for position := range m.diffs {
		size := float64(m.starts[position+2] - m.starts[position])
		m.margins[position] = drawMargin(input.drawProbability, size, input.beta)
		sumDown(m.diffs[position], m.pair(position), []float64{earlierTerm, laterTerm})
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

// pair returns the team performances forming difference diff.
func (m *match) pair(diff int) []*node {
	return []*node{m.teams[diff], m.teams[diff+1]}
}

// members returns the performance nodes of team i.
func (m *match) members(i int) []*node {
	return m.perfs[m.starts[i]:m.starts[i+1]]
}

// fold sends the difference sum and folds in the result of pair diff, returning
// the change of the difference node.
func (m *match) fold(diff int) (float64, error) {
	sumDown(m.diffs[diff], m.pair(diff), []float64{earlierTerm, laterTerm})

	change, err := truncateUp(m.diffs[diff], m.ties[diff], m.margins[diff])
	if err != nil {
		return 0, errorcontext.Of(err, "folding in the result between the teams in rank positions %d and %d",
			diff, diff+1)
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
	return m.sweep(0, len(m.diffs)-1, laterIndex)
}

// stepBackward sweeps right to left over every difference except the first,
// sending each towards its earlier team, and returns the largest change.
func (m *match) stepBackward() (float64, error) {
	return m.sweep(len(m.diffs)-1, 0, earlierIndex)
}

// sweep folds in the result of the differences from first up to last, which it
// does not reach, walking towards it, and sends each difference to the pair
// node's term at index towards; it returns the largest change of the sweep.
func (m *match) sweep(first, last, towards int) (float64, error) {
	step := 1
	if last < first {
		step = -1
	}

	largest := 0.0

	for diff := first; diff != last; diff += step {
		change, err := m.fold(diff)
		if err != nil {
			return 0, err
		}

		sumUp(m.diffs[diff], m.pair(diff), []float64{earlierTerm, laterTerm}, towards)

		largest = math.Max(largest, change)
	}

	return largest, nil
}

// finalUpward sends the differences to the outer teams, the team performances
// to the members and the performances to the skills.
func finalUpward(m *match, input scheduleInput) {
	last := len(m.diffs) - 1
	coeffs := []float64{earlierTerm, laterTerm}
	sumUp(m.diffs[0], m.pair(0), coeffs, earlierIndex)
	sumUp(m.diffs[last], m.pair(last), coeffs, laterIndex)

	betaSquared := input.beta * input.beta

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
