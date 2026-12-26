// This file is the public API of the trueskill package: the configuration
// options, the system value and the entry points that rate matches.

package trueskill

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	matchranks "github.com/larsartmann/go-rating/internal/ranks"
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
// is outside its valid range, that an option is nil, or that a method got a
// system that is nil or the zero value.
var ErrInvalidOption error = errorfamily.NewRejection("trueskill.invalid_option", "invalid option")

// TrueSkill is Microsoft's TrueSkill rating system. A system comes from New
// or Default. The zero value is no system, and a nil pointer reads as the zero
// value: every method that can return an error rejects both with an error
// wrapping ErrInvalidOption.
type TrueSkill struct {
	mu              float64
	sigma           float64
	beta            float64
	tau             float64
	drawProbability float64
}

// New returns a TrueSkill system with Microsoft's settings changed by the
// options, which apply in order, or an error wrapping ErrInvalidOption when a
// setting is out of range or an option is nil: mu, sigma and beta must be
// finite (sigma and beta positive), tau finite and non-negative, and the draw
// probability in [0, 1).
func New(options ...Option) (*TrueSkill, error) {
	t := Default()

	for position, option := range options {
		if option == nil {
			return nil, errorcontext.NilOption(ErrInvalidOption, position)
		}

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

// Newcomer returns the skill of a competitor with no match history: the zero
// skill for a system that is nil or the zero value.
func (t *TrueSkill) Newcomer() Skill {
	t = t.orZero()

	return Skill{Mu: t.mu, Sigma: t.sigma}
}

// Rate rates a match of individual competitors, one skill per side, and
// returns the posterior skills in input order; see RateTeams. It is RateTeams
// for one-member teams through rating.RateSingles. A system that is nil or
// the zero value is rejected first.
func (t *TrueSkill) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	return rating.RateSingles(t, skills, m)
}

// RateTeams rates a match of teams and returns every member's posterior skill
// with the teams and their members in input order. Nil ranks mean the input
// order is the finishing order; nil weights mean everyone plays in full. A
// system that is nil or the zero value is rejected first. Errors of the
// message schedule are returned as they are.
func (t *TrueSkill) RateTeams(teams [][]Skill, m rating.Match) ([][]Skill, error) {
	if err := t.check(); err != nil {
		return nil, err
	}

	if err := t.checkTeams(teams, m); err != nil {
		return nil, err
	}

	ranks := m.Ranks
	if ranks == nil { // nil ranks mean the input order is the finishing order
		ranks = matchranks.InputRanks(len(teams))
	}

	order := matchranks.RankOrder(ranks)
	input := scheduleInput{beta: t.beta, tau: t.tau, drawProbability: t.drawProbability}

	rated, err := runSchedule(input, reorder(teams, ranks, m.Weights, order))
	if err != nil {
		return nil, err
	}

	return restore(rated, order), nil
}

// reorder sorts the teams, their ranks and their weights into ascending rank
// order, following the positions in order.
func reorder(teams [][]Skill, ranks []int, weights [][]float64, order []int) []team {
	sorted := make([]team, len(order))
	for position, i := range order {
		var row []float64
		if weights != nil {
			row = weights[i]
		}

		sorted[position] = team{skills: teams[i], rank: ranks[i], weights: row}
	}

	return sorted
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
