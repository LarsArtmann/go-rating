// Package glicko2 implements Professor Mark E. Glickman's Glicko-2 rating
// system ("Example of the Glicko-2 system", 2012): a rating period updates
// rating, deviation and volatility; an idle period grows only the deviation.
package glicko2

import (
	"errors"
	"fmt"
	"math"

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
	minSides          = 2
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

// ErrInvalidOption is returned when a value is one the system cannot use.
var ErrInvalidOption = errors.New("glicko2: invalid option")

// ErrMismatchedResult is returned when opponents and outcomes differ in length.
var ErrMismatchedResult = errors.New("glicko2: opponents and outcomes differ in length")

// New returns a Glicko2 system configured by the options in order on top of
// Default's settings and validated afterwards: tau must be finite and in the
// closed range 0.3 to 1.2, the initial values finite with positive deviation
// and volatility; anything else wraps ErrInvalidOption and names the value.
func New(options ...Option) (*Glicko2, error) {
	g := Default()
	for _, option := range options {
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
	if !finite(g.tau) || g.tau < minTau || g.tau > maxTau {
		return fmt.Errorf("%w: tau is %v", ErrInvalidOption, g.tau)
	}

	if !finite(g.initial.Rating) || !finite(g.initial.Deviation) || !finite(g.initial.Volatility) ||
		g.initial.Deviation <= 0 || g.initial.Volatility <= 0 {
		return fmt.Errorf("%w: initial rating %v, deviation %v, volatility %v",
			ErrInvalidOption, g.initial.Rating, g.initial.Deviation, g.initial.Volatility)
	}

	return nil
}

// Newcomer returns the skill of a competitor with no history.
func (g *Glicko2) Newcomer() Skill { return g.initial }

// RatePeriod returns the player's skill after one rating period, steps 1 to 8
// of the paper: outcomes[i] is the player's result against opponents[i]; the
// slices must have the same length and every skill and outcome must be usable.
func (g *Glicko2) RatePeriod(player Skill, opponents []Skill, outcomes []rating.Outcome) (Skill, error) {
	if len(opponents) != len(outcomes) {
		return Skill{}, fmt.Errorf("%w: %d opponents, %d outcomes", ErrMismatchedResult, len(opponents), len(outcomes))
	}

	if err := checkPlayers(player, opponents); err != nil {
		return Skill{}, err
	}

	if err := checkOutcomes(outcomes); err != nil {
		return Skill{}, err
	}

	mu := (player.Rating - scaleCenter) / scaleFactor
	phi := player.Deviation / scaleFactor

	varianceSum, deltaSum := opponentSums(mu, opponents, outcomes)
	if varianceSum == 0 {
		// No informative games, so only the paper's idle-period rule applies.
		return g.Idle(player, 1)
	}

	v := 1 / varianceSum

	sigma, err := newVolatility(player.Volatility, phi, v, v*deltaSum, g.tau)
	if err != nil {
		return Skill{}, fmt.Errorf("new volatility: %w", err)
	}

	return newSkill(mu, phi, sigma, v, deltaSum), nil
}

// Idle returns the player's skill after periods rating periods in a row
// without competition: rating and volatility stay unchanged and the deviation
// grows each period per the paper's idle rule, capped at the newcomer deviation.
func (g *Glicko2) Idle(player Skill, periods int) (Skill, error) {
	if periods < 0 {
		return Skill{}, fmt.Errorf("%w: periods is %d", ErrInvalidOption, periods)
	}

	if err := checkSkill(player); err != nil {
		return Skill{}, fmt.Errorf("player: %w", err)
	}

	if periods == 0 {
		return player, nil
	}

	phi := player.Deviation / scaleFactor
	for range periods {
		// Step 6 without a game: phi grows to sqrt(phi^2 + sigma^2).
		phi = math.Sqrt(phi*phi + player.Volatility*player.Volatility)
	}

	return Skill{
		Rating:     player.Rating,
		Deviation:  math.Min(scaleFactor*phi, g.initial.Deviation),
		Volatility: player.Volatility,
	}, nil
}

// Duel rates each side in its own rating period against the other's pre-match
// skill: a with outcome and b with the outcome's Opposite().
func (g *Glicko2) Duel(a, b Skill, outcome rating.Outcome) (Skill, Skill, error) {
	aSkill, err := g.RatePeriod(a, []Skill{b}, []rating.Outcome{outcome})
	if err != nil {
		return Skill{}, Skill{}, err
	}

	bSkill, err := g.RatePeriod(b, []Skill{a}, []rating.Outcome{outcome.Opposite()})
	if err != nil {
		return Skill{}, Skill{}, err
	}

	return aSkill, bSkill, nil
}

// Rate replays m as one duel per ordered pair of sides in rank order, so
// matches with any number of sides are rated; inputs are never modified and
// the results keep the input order.
func (g *Glicko2) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	return rating.Pairwise(g).Rate(skills, m)
}

// ExpectedScore returns each side's expected score per game when every side
// plays every other side once: pairwise the paper's E, summed per side and
// averaged over the side's number of opponents, so with two sides the value
// is that side's expected score against the other; the values keep the input
// order and two sides' values sum to one only when their deviations are equal.
func (g *Glicko2) ExpectedScore(skills []Skill) ([]float64, error) {
	if len(skills) < minSides {
		return nil, fmt.Errorf("%w: got %d", rating.ErrTooFewSides, len(skills))
	}

	for side, skill := range skills {
		if err := checkSkill(skill); err != nil {
			return nil, fmt.Errorf("side %d: %w", side, err)
		}
	}

	return expectedScores(skills), nil
}

// newSkill converts back to the Glicko scale after the paper's steps 6 to 8;
// deltaSum is the sum of step 4, which step 7 reuses for the new rating.
func newSkill(mu, phi, sigma, v, deltaSum float64) Skill {
	phiStar := math.Sqrt(phi*phi + sigma*sigma)
	phiPrime := 1 / math.Sqrt(1/(phiStar*phiStar)+1/v)
	muPrime := mu + phiPrime*phiPrime*deltaSum

	return Skill{
		Rating:     scaleFactor*muPrime + scaleCenter,
		Deviation:  scaleFactor * phiPrime,
		Volatility: sigma,
	}
}

// opponentSums returns the variance sum of step 3 and the improvement sum of
// steps 4 and 7 over the player's opponents; mu is on the Glicko-2 scale.
func opponentSums(mu float64, opponents []Skill, outcomes []rating.Outcome) (varianceSum, deltaSum float64) {
	for j, opponent := range opponents {
		g := gOf(opponent.Deviation / scaleFactor)
		e := expectedOf(mu, (opponent.Rating-scaleCenter)/scaleFactor, g)
		varianceSum += g * g * e * (1 - e)
		deltaSum += g * (outcomes[j].Points() - e)
	}

	return varianceSum, deltaSum
}

// expectedScores returns each side's expected score per game of a round robin
// where every side plays every other once: the sum of the pairwise paper E
// values averaged over the side's opponents.
func expectedScores(skills []Skill) []float64 {
	mus := make([]float64, len(skills))

	gs := make([]float64, len(skills))
	for i, skill := range skills {
		mus[i] = (skill.Rating - scaleCenter) / scaleFactor
		gs[i] = gOf(skill.Deviation / scaleFactor)
	}

	scores := make([]float64, len(skills))

	opponents := len(skills) - 1 // every side plays every other side once
	for i := range skills {
		for j := range skills {
			if j == i {
				continue
			}

			scores[i] += expectedOf(mus[i], mus[j], gs[j])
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

// checkPlayers validates the player and every opponent of a rating period.
func checkPlayers(player Skill, opponents []Skill) error {
	if err := checkSkill(player); err != nil {
		return fmt.Errorf("player: %w", err)
	}

	for j, opponent := range opponents {
		if err := checkSkill(opponent); err != nil {
			return fmt.Errorf("opponent %d: %w", j, err)
		}
	}

	return nil
}

// checkOutcomes rejects any outcome other than win, draw or loss.
func checkOutcomes(outcomes []rating.Outcome) error {
	for j, outcome := range outcomes {
		switch outcome {
		case rating.Win, rating.Draw, rating.Loss:
		default:
			return fmt.Errorf("%w: outcome %d is %v", rating.ErrUnsupported, j, outcome)
		}
	}

	return nil
}

// checkSkill validates one skill: everything finite, deviation and volatility positive.
func checkSkill(s Skill) error {
	if !finite(s.Rating) || !finite(s.Deviation) || !finite(s.Volatility) {
		return fmt.Errorf("%w: rating %v, deviation %v, volatility %v",
			rating.ErrNonFiniteSkill, s.Rating, s.Deviation, s.Volatility)
	}

	if s.Deviation <= 0 || s.Volatility <= 0 {
		return fmt.Errorf("%w: deviation %v, volatility %v", ErrInvalidOption, s.Deviation, s.Volatility)
	}

	return nil
}

// finite reports whether v is a usable number: neither NaN nor infinite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
