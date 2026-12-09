// Package glicko2 implements Professor Mark E. Glickman's Glicko-2 rating
// system ("Example of the Glicko-2 system", 2012): a rating period updates
// rating, deviation and volatility; an idle period grows only the deviation.
package glicko2

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/duel"
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// Named constants of the Glicko-2 system, so the formulas carry no magic numbers.
const (
	scaleFactor       = 173.7178 // Glicko <-> Glicko-2 scale conversion, steps 2 and 8
	scaleCenter       = 1500.0   // the rating that maps to zero on the Glicko-2 scale
	defaultRating     = scaleCenter
	defaultDeviation  = 350.0
	defaultVolatility = 0.06
	defaultTau        = 0.5
	minTau, maxTau    = 0.3, 1.2 // Glickman's reasonable range for tau
)

// Skill is one competitor's Glicko-2 strength estimate: a rating, the rating
// deviation around it and the volatility of the deviation.
type Skill struct {
	Rating     float64 `json:"rating"`     // strength estimate on the Glicko scale
	Deviation  float64 `json:"deviation"`  // standard deviation around Rating
	Volatility float64 `json:"volatility"` // expected fluctuation of the Deviation
}

// Score returns the rating.
func (s Skill) Score() float64 { return s.Rating }

// Uncertainty returns the rating deviation, so Skill satisfies rating.Uncertain.
func (s Skill) Uncertainty() float64 { return s.Deviation }

// Glicko2 is the Glicko-2 rating system with the system constant tau, which
// constrains how far the volatility may move per period, and the newcomer skill.
// A system comes from New or Default; the settings of the zero value are all zero.
type Glicko2 struct {
	tau     float64
	initial Skill
}

// Option changes one setting of a Glicko2 system while New builds it.
type Option func(*Glicko2) error

// Tau returns an Option that sets the system constant tau of the paper's step 1.
func Tau(tau float64) Option {
	return func(g *Glicko2) error {
		g.tau = tau

		return nil
	}
}

// Initial returns an Option that sets the skill a Newcomer starts from.
func Initial(rating, deviation, volatility float64) Option {
	return func(g *Glicko2) error {
		g.initial = Skill{Rating: rating, Deviation: deviation, Volatility: volatility}

		return nil
	}
}

// ErrInvalidOption is returned when an option or a skill holds a value the
// system cannot use, or when an option is nil.
var ErrInvalidOption error = errorfamily.NewRejection("glicko2.invalid_option", "invalid option")

// ErrMismatchedResult is returned when opponents and outcomes differ in length.
var ErrMismatchedResult error = errorfamily.NewRejection(
	"glicko2.mismatched_result",
	"opponents and outcomes differ in length",
)

// New returns a Glicko2 system configured by the options in order on top of
// Default's settings and validated afterwards: tau must be finite and in the
// closed range 0.3 to 1.2, the initial values finite with positive deviation
// and volatility, and no option may be nil; anything else wraps
// ErrInvalidOption and names the value or the option.
func New(options ...Option) (*Glicko2, error) {
	g := Default()

	for position, option := range options {
		if option == nil {
			return nil, errorcontext.NilOption(ErrInvalidOption, position)
		}

		if err := option(g); err != nil {
			return nil, err
		}
	}

	if err := g.validate(); err != nil {
		return nil, err
	}

	return g, nil
}

// Default returns a Glicko2 system with Glickman's settings: rating 1500, deviation 350, volatility 0.06 and tau 0.5.
func Default() *Glicko2 {
	return &Glicko2{
		tau:     defaultTau,
		initial: Skill{Rating: defaultRating, Deviation: defaultDeviation, Volatility: defaultVolatility},
	}
}

// validate rejects a configuration the Glicko-2 system cannot rate with.
func (g *Glicko2) validate() error {
	if !mathx.Finite(g.tau) || g.tau < minTau || g.tau > maxTau {
		return errorcontext.Of(ErrInvalidOption, "tau is %v, it must be finite and in the range from %v to %v",
			g.tau, minTau, maxTau)
	}

	initial := g.initial
	if !mathx.Finite(initial.Rating) || !mathx.Finite(initial.Deviation) || !mathx.Finite(initial.Volatility) {
		return errorcontext.Of(
			ErrInvalidOption,
			"the initial rating is %v, the initial deviation is %v and the initial volatility is %v, they must be finite",
			initial.Rating,
			initial.Deviation,
			initial.Volatility,
		)
	}

	switch {
	case initial.Deviation <= 0:
		return errorcontext.Of(ErrInvalidOption, "the initial deviation is %v, it must be positive", initial.Deviation)
	case initial.Volatility <= 0:
		return errorcontext.Of(
			ErrInvalidOption,
			"the initial volatility is %v, it must be positive",
			initial.Volatility,
		)
	}

	return nil
}

// Newcomer returns the skill of a competitor with no history.
func (g *Glicko2) Newcomer() Skill { return g.initial }

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side: each side is rated in its own rating period
// against the other's pre-match skill, with outcome and its Opposite(). An
// unusable skill is rejected first, naming its side: 0 for a and 1 for b.
func (g *Glicko2) Duel(a, b Skill, outcome rating.Outcome) (Skill, Skill, error) {
	if err := duel.CheckSides([]Skill{a, b}, checkSkill); err != nil {
		return Skill{}, Skill{}, err
	}

	return duel.Duel(a, b, outcome, g.RatePeriod)
}

// Rate replays m as one duel per ordered pair of sides in rank order, so
// matches with any number of sides are rated; inputs are never modified and
// the results keep the input order. An unusable skill is rejected first,
// naming its side.
func (g *Glicko2) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	if err := duel.CheckSides(skills, checkSkill); err != nil {
		return nil, err
	}

	rated, err := rating.Pairwise(g).Rate(skills, m)
	if err != nil {
		return nil, err
	}

	return rated, nil
}

// ExpectedScore returns each side's expected score per game when every side
// plays every other side once: pairwise the paper's E, summed per side and
// averaged over the side's number of opponents, so with two sides the value
// is that side's expected score against the other; the values keep the input
// order and two sides' values sum to one only when their deviations are equal.
func (g *Glicko2) ExpectedScore(skills []Skill) ([]float64, error) {
	if err := duel.CheckSides(skills, checkSkill); err != nil {
		return nil, err
	}

	return expectedScores(skills), nil
}

// expectedScores returns each side's expected score per game of a round robin
// where every side plays every other once: the sum of the pairwise paper E
// values averaged over the side's opponents.
func expectedScores(skills []Skill) []float64 {
	mus := make([]float64, len(skills))

	opponentGs := make([]float64, len(skills))
	for i, skill := range skills {
		mus[i] = (skill.Rating - scaleCenter) / scaleFactor
		opponentGs[i] = gOf(skill.Deviation / scaleFactor)
	}

	scores := make([]float64, len(skills))

	opponents := len(skills) - 1 // every side plays every other side once
	for i := range skills {
		for j := range skills {
			if j == i {
				continue
			}

			scores[i] += expectedOf(mus[i], mus[j], opponentGs[j])
		}

		scores[i] /= float64(opponents)
	}

	return scores
}

// gOf returns g(phi) of step 3 of the paper, the weight of an opponent.
func gOf(phi float64) float64 {
	return 1 / math.Sqrt(1+3*phi*phi/(math.Pi*math.Pi))
}

// expectedOf returns E(mu, muJ, phiJ) of step 3 of the paper.
func expectedOf(mu, muJ, g float64) float64 {
	return 1 / (1 + math.Exp(-g*(mu-muJ)))
}

// checkSkill validates one skill: everything finite, deviation and volatility positive.
func checkSkill(skill Skill) error {
	if !mathx.Finite(skill.Rating) || !mathx.Finite(skill.Deviation) || !mathx.Finite(skill.Volatility) {
		return errorcontext.Of(rating.ErrNonFiniteSkill,
			"rating is %v, deviation is %v and volatility is %v, they must be finite",
			skill.Rating, skill.Deviation, skill.Volatility)
	}

	if skill.Deviation <= 0 || skill.Volatility <= 0 {
		return errorcontext.Of(ErrInvalidOption, "deviation is %v and volatility is %v, they must be positive",
			skill.Deviation, skill.Volatility)
	}

	return nil
}
