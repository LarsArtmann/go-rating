// This file is the public API of the trueskill package: the configuration
// options, the system value and the entry points that rate matches.

package trueskill

import (
	"errors"
	"sort"

	"github.com/larsartmann/go-rating/rating"
)

// Microsoft's settings, the values Default and New start from.
const (
	// defaultMu is the mean of a newcomer's skill.
	defaultMu = 25.0
	// defaultSigma is the standard deviation of a newcomer's skill.
	defaultSigma = 25.0 / 3.0
	// defaultBeta is the standard deviation of a player's performance.
	defaultBeta = 25.0 / 6.0
	// defaultTau is the amount the skill drifts between matches.
	defaultTau = 25.0 / 300.0
	// defaultDrawProbability is the chance of a tie the system assumes.
	defaultDrawProbability = 0.1
	// certainDraw is the exclusive upper bound of the draw probability.
	certainDraw = 1.0
)

// *TrueSkill rates teams of competitors, so it satisfies the library's team
// contract.
var _ rating.TeamSystem[Skill] = (*TrueSkill)(nil)

// Score returns the skill's mean, which lets Skill satisfy rating.Skill.
func (s Skill) Score() float64 {
	return s.Mu
}

// Uncertainty returns the standard deviation of the skill.
func (s Skill) Uncertainty() float64 { return s.Sigma }

// Skill is a TrueSkill rating: the mean and standard deviation of a
// competitor's skill.
type Skill struct {
	Mu    float64 `json:"mu"`
	Sigma float64 `json:"sigma"`
}

// Option customizes a TrueSkill system; New applies every option in order.
type Option func(*TrueSkill) error

// Mu sets the mean of a newcomer's skill to mu.
func Mu(mu float64) Option {
	return func(t *TrueSkill) error {
		t.mu = mu

		return nil
	}
}

// Sigma sets the standard deviation of a newcomer's skill to sigma.
func Sigma(sigma float64) Option {
	return func(t *TrueSkill) error {
		t.sigma = sigma

		return nil
	}
}

// Beta sets the standard deviation of a player's performance to beta.
func Beta(beta float64) Option {
	return func(t *TrueSkill) error {
		t.beta = beta

		return nil
	}
}

// Tau sets the amount tau the skill drifts between matches.
func Tau(tau float64) Option {
	return func(t *TrueSkill) error {
		t.tau = tau

		return nil
	}
}

// DrawProbability sets the assumed chance p of a tie.
func DrawProbability(p float64) Option {
	return func(t *TrueSkill) error {
		t.drawProbability = p

		return nil
	}
}

// ErrInvalidOption reports that a setting of the system or a skill deviation
// is outside its valid range.
var ErrInvalidOption = errors.New("trueskill: invalid option")

// TrueSkill is Microsoft's TrueSkill rating system.
type TrueSkill struct {
	mu              float64
	sigma           float64
	beta            float64
	tau             float64
	drawProbability float64
}

// New returns a TrueSkill system with Microsoft's settings changed by the
// options, which apply in order, or an error wrapping ErrInvalidOption when a
// setting is out of range: mu, sigma and beta must be finite (sigma and beta
// positive), tau finite and non-negative, and the draw probability in [0, 1).
func New(options ...Option) (*TrueSkill, error) {
	t := Default()
	for _, option := range options {
		if err := option(t); err != nil {
			return nil, err
		}
	}

	if err := t.validate(); err != nil {
		return nil, err
	}

	return t, nil
}

// Default returns a TrueSkill system with Microsoft's settings: mean 25,
// deviation 25/3, beta 25/6, dynamics 25/300 and draw probability 0.1.
func Default() *TrueSkill {
	return &TrueSkill{
		mu:              defaultMu,
		sigma:           defaultSigma,
		beta:            defaultBeta,
		tau:             defaultTau,
		drawProbability: defaultDrawProbability,
	}
}

// Newcomer returns the skill of a competitor with no match history.
func (t *TrueSkill) Newcomer() Skill {
	return Skill{Mu: t.mu, Sigma: t.sigma}
}

// Rate rates a match of individual competitors, one skill per side, and
// returns the posterior skills in input order; see RateTeams.
func (t *TrueSkill) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	teams := make([][]Skill, len(skills))
	for i, skill := range skills {
		teams[i] = []Skill{skill}
	}

	rated, err := t.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	singles := make([]Skill, len(rated))
	for i, team := range rated {
		singles[i] = team[0]
	}

	return singles, nil
}

// RateTeams rates a match of teams and returns every member's posterior skill
// with the teams and their members in input order. Nil ranks mean the input
// order is the finishing order; nil weights mean everyone plays in full.
// Errors of the message schedule are returned as they are.
func (t *TrueSkill) RateTeams(teams [][]Skill, m rating.Match) ([][]Skill, error) {
	if err := t.checkTeams(teams, m); err != nil {
		return nil, err
	}

	ranks := ranksOf(teams, m)
	order := sortedOrder(ranks)
	sortedTeams, sortedRanks, sortedWeights := reorder(teams, ranks, m.Weights, order)
	input := scheduleInput{beta: t.beta, tau: t.tau, drawProbability: t.drawProbability}

	rated, err := runSchedule(input, sortedTeams, sortedRanks, sortedWeights)
	if err != nil {
		return nil, err
	}

	return restore(rated, order), nil
}

// ranksOf returns the rank of every team: the ranks of the match, or the
// input order when the match gives none.
func ranksOf(teams [][]Skill, m rating.Match) []int {
	if m.Ranks != nil {
		return m.Ranks
	}

	ranks := make([]int, len(teams))
	for i := range ranks {
		ranks[i] = i
	}

	return ranks
}

// sortedOrder returns the team positions that sort the ranks ascending, ties
// keeping their input order.
func sortedOrder(ranks []int) []int {
	order := make([]int, len(ranks))
	for i := range order {
		order[i] = i
	}

	sort.SliceStable(order, func(a, b int) bool {
		return ranks[order[a]] < ranks[order[b]]
	})

	return order
}

// reorder sorts the teams, their ranks and their weights into ascending rank
// order, following the positions in order.
func reorder(teams [][]Skill, ranks []int, weights [][]float64, order []int) ([][]Skill, []int, [][]float64) {
	sortedTeams := make([][]Skill, len(order))
	sortedRanks := make([]int, len(order))

	sortedWeights := make([][]float64, len(order))
	for pos, i := range order {
		sortedTeams[pos] = teams[i]

		sortedRanks[pos] = ranks[i]
		if weights != nil {
			sortedWeights[pos] = weights[i]
		}
	}

	return sortedTeams, sortedRanks, sortedWeights
}

// restore maps the posteriors of the sorted teams back to input order.
func restore(sorted [][]Skill, order []int) [][]Skill {
	teams := make([][]Skill, len(order))
	for pos, i := range order {
		teams[i] = sorted[pos]
	}

	return teams
}

var _ rating.Uncertain = Skill{Mu: 0, Sigma: 0}
