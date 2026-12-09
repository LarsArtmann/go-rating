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
// team and member order.
func runSchedule(input scheduleInput, teams []team) ([][]Skill, error) {
	m := buildMatch(teams)

	downwardPass(m, input)
	buildDifferences(m, input)

	if err := iterate(m); err != nil {
		return nil, err
	}

	finalUpward(m, input)

	return posterior(m), nil
}

// downwardPass sends the priors, the likelihoods and the team performances.
func downwardPass(m *match, input scheduleInput) {
	betaSquared := input.beta * input.beta

	for i := range m.sides {
		s := &m.sides[i]
		for j := range s.members {
			priorDown(s.members[j].skill, s.members[j].prior.Mu, s.members[j].prior.Sigma, input.tau)
			likelihoodDown(s.members[j].skill, s.members[j].perf, betaSquared)
		}

		sumDown(s.total, s.performances(), s.participations())
	}
}

// buildDifferences sends the team performances into the difference nodes.
func buildDifferences(m *match, input scheduleInput) {
	for x := range m.between {
		size := float64(len(m.sides[x].members) + len(m.sides[x+1].members))
		m.between[x].margin = drawMargin(input.drawProbability, size, input.beta)
		sumDown(m.between[x].node, m.pair(x), differenceCoeffs())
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
		if len(m.between) == 1 {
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

// pair returns the team performances forming the difference between the sides
// x and x+1.
func (m *match) pair(x int) []*node {
	return []*node{m.sides[x].total, m.sides[x+1].total}
}

// differenceCoeffs returns the coefficients of the two team performances in a
// difference: the earlier team's performance plus the later team's.
func differenceCoeffs() []float64 {
	return []float64{earlierTerm, laterTerm}
}

// fold sends the difference sum and folds in the result of the difference x,
// returning the change of the difference node.
func (m *match) fold(x int) (float64, error) {
	sumDown(m.between[x].node, m.pair(x), differenceCoeffs())

	change, err := truncateUp(m.between[x].node, m.between[x].tie, m.between[x].margin)
	if err != nil {
		return 0, errorcontext.In(err, "the result between the teams in rank positions %d and %d", x, x+1)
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
	return m.sweep(0, len(m.between)-1, laterIndex)
}

// stepBackward sweeps right to left over every difference except the first,
// sending each towards its earlier team, and returns the largest change.
func (m *match) stepBackward() (float64, error) {
	return m.sweep(len(m.between)-1, 0, earlierIndex)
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

		sumUp(m.between[diff].node, m.pair(diff), differenceCoeffs(), towards)

		largest = math.Max(largest, change)
	}

	return largest, nil
}

// finalUpward sends the differences to the outer teams, the team performances
// to the members and the performances to the skills.
func finalUpward(m *match, input scheduleInput) {
	last := len(m.between) - 1
	coeffs := differenceCoeffs()
	sumUp(m.between[0].node, m.pair(0), coeffs, earlierIndex)
	sumUp(m.between[last].node, m.pair(last), coeffs, laterIndex)

	betaSquared := input.beta * input.beta

	for i := range m.sides {
		s := &m.sides[i]
		perfs, weights := s.performances(), s.participations()
		for j := range s.members {
			sumUp(s.total, perfs, weights, j)
		}

		for j := range s.members {
			likelihoodUp(s.members[j].skill, s.members[j].perf, betaSquared)
		}
	}
}

// posterior returns all members' skills in team and member order.
func posterior(m *match) [][]Skill {
	out := make([][]Skill, len(m.sides))
	for i, s := range m.sides {
		out[i] = make([]Skill, len(s.members))
		for j, one := range s.members {
			out[i][j] = Skill{Mu: one.skill.marginal.mu(), Sigma: one.skill.marginal.sigma()}
		}
	}

	return out
}
