// Package glicko implements Professor Mark E. Glickman's original Glicko
// rating system ("The Glicko system", 1999): a rating period updates a
// player's rating and rating deviation, an idle period grows only the
// deviation, and duels, many-sided matches and predictions build on it.
package glicko

import (
	"errors"
	"fmt"
	"math"

	"github.com/larsartmann/go-rating/rating"
)

// Named constants of the Glicko system, so the formulas below carry no magic
// numbers.
const (
	scale            = 400.0             // the 400-point scale of the paper's formulas
	q                = math.Ln10 / scale // the paper's constant, ln(10)/400 = 0.0057565
	defaultRating    = 1500              // step 1a: an unrated player's rating
	defaultDeviation = 350               // step 1a: an unrated player's rating deviation
	maxDeviation     = 350               // step 1b: no deviation grows past an unrated player's
	minDeviation     = 30                // the paper's recommended deviation floor
	typicalDeviation = 50                // the deviation of a typical established player
	driftPeriods     = 30                // idle periods that take typicalDeviation up to maxDeviation
	minSides         = 2                 // fewest sides an expected score can be predicted for
)

// Skill is one competitor's Glicko strength estimate: a rating and the rating
// deviation around it.
type Skill struct {
	Rating    float64 `json:"rating"`    // strength estimate on the Glicko scale
	Deviation float64 `json:"deviation"` // standard deviation around Rating
}

// Score returns the rating.
func (s Skill) Score() float64 { return s.Rating }

// Uncertainty returns the rating deviation, so Skill satisfies rating.Uncertain.
func (s Skill) Uncertainty() float64 { return s.Deviation }

// Glicko is the original Glicko rating system: it holds the rating-period
// constant c, which grows the deviation of players who do not compete.
type Glicko struct {
	c       float64
	initial Skill
}

// Option changes one setting of a Glicko system while New builds it.
type Option func(*Glicko) error

// C returns an Option that sets the rating-period constant c, see Idle.
func C(c float64) Option {
	return func(g *Glicko) error {
		g.c = c

		return nil
	}
}

// Initial returns an Option that sets the rating and deviation a Newcomer starts from.
func Initial(rating, deviation float64) Option {
	return func(g *Glicko) error {
		g.initial = Skill{Rating: rating, Deviation: deviation}

		return nil
	}
}

var (
	// ErrInvalidOption is returned when a configuration or skill value is one
	// the Glicko system cannot use.
	ErrInvalidOption = errors.New("glicko: invalid option")

	// ErrMismatchedResult is returned when the opponents and the outcomes of a
	// rating period do not have the same length.
	ErrMismatchedResult = errors.New("glicko: opponents and outcomes differ in length")
)

// New returns a Glicko system configured by the options in order on top of
// Default's settings, and validates it afterwards: c must be finite and
// positive, the initial rating finite and the initial deviation finite and
// positive. Anything else is an error wrapping ErrInvalidOption that names
// the offending value.
func New(options ...Option) (*Glicko, error) {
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

// Default returns a Glicko system with Glickman's settings: rating 1500,
// deviation 350 and c taking a typical deviation of 50 to 350 over 30
// rating periods, sqrt((350^2 - 50^2) / 30) = 63.2.
func Default() *Glicko {
	return &Glicko{
		c:       math.Sqrt((maxDeviation*maxDeviation - typicalDeviation*typicalDeviation) / driftPeriods),
		initial: Skill{Rating: defaultRating, Deviation: defaultDeviation},
	}
}

// validate rejects a configuration the Glicko system cannot rate with.
func (g *Glicko) validate() error {
	if !finite(g.c) || g.c <= 0 {
		return fmt.Errorf("%w: c is %v", ErrInvalidOption, g.c)
	}

	if !finite(g.initial.Rating) {
		return fmt.Errorf("%w: initial rating is %v", ErrInvalidOption, g.initial.Rating)
	}

	if !finite(g.initial.Deviation) || g.initial.Deviation <= 0 {
		return fmt.Errorf("%w: initial deviation is %v", ErrInvalidOption, g.initial.Deviation)
	}

	return nil
}

// Newcomer returns the skill of a competitor with no history.
func (g *Glicko) Newcomer() Skill { return g.initial }

// RatePeriod returns the player's skill after one rating period, steps 1 and
// 2 of the paper: outcomes[i] is the player's result against opponents[i],
// all simultaneous. Step 1b first grows the deviation by c since the last
// period, never past an unrated player's deviation, then the games shrink it,
// never under the paper's recommended floor. The slices must have the same
// length and every skill and outcome must be usable; a gameless period applies the growth only.
func (g *Glicko) RatePeriod(player Skill, opponents []Skill, outcomes []rating.Outcome) (Skill, error) {
	if len(opponents) != len(outcomes) {
		return Skill{}, fmt.Errorf("%w: %d opponents, %d outcomes", ErrMismatchedResult, len(opponents), len(outcomes))
	}

	if err := checkPlayers(player, opponents); err != nil {
		return Skill{}, err
	}

	if err := checkOutcomes(outcomes); err != nil {
		return Skill{}, err
	}

	if len(opponents) == 0 {
		return g.Idle(player, 1) // step 2 without games reduces to step 1b
	}

	rd := idleDeviation(player.Deviation, g.c, 1)
	deltaSum, dSquared := opponentSums(player.Rating, opponents, outcomes)
	info := 1/(rd*rd) + 1/dSquared

	return Skill{
		Rating:    player.Rating + q/info*deltaSum,
		Deviation: math.Max(math.Sqrt(1/info), minDeviation),
	}, nil
}

// Idle returns the player's skill after periods rating periods in a row
// without competition, the paper's rule for an idle player applied t times:
// the rating is unchanged and the deviation grows by c each period,
// min(sqrt(RD^2 + c^2*t), 350), never under the paper's recommended floor.
// A negative periods is an error wrapping ErrInvalidOption and zero returns
// the player unchanged.
func (g *Glicko) Idle(player Skill, periods int) (Skill, error) {
	if periods < 0 {
		return Skill{}, fmt.Errorf("%w: periods is %d", ErrInvalidOption, periods)
	}

	if err := checkSkill(player); err != nil {
		return Skill{}, fmt.Errorf("player: %w", err)
	}

	if periods == 0 {
		return player, nil
	}

	return Skill{
		Rating:    player.Rating,
		Deviation: idleDeviation(player.Deviation, g.c, float64(periods)),
	}, nil
}

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side: each side is rated in its own rating period
// against the other's pre-match skill, with outcome and its Opposite().
func (g *Glicko) Duel(a, b Skill, outcome rating.Outcome) (Skill, Skill, error) {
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

// Rate returns the posterior skills after the sides finished the match m,
// replaying it as one duel per ordered pair of sides with rating.Pairwise.
func (g *Glicko) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	return rating.Pairwise(g).Rate(skills, m)
}

// ExpectedScore returns each side's expected score per game from playing
// every other side once: the paper's E with the opponent's deviation, summed
// per side over the games and averaged over the side's number of opponents.
// With two sides, each value is that side's expected score against the other,
// and the two values sum to one only when the sides' deviations are equal. At
// least two sides are needed, else an error wrapping rating.ErrTooFewSides.
func (g *Glicko) ExpectedScore(skills []Skill) ([]float64, error) {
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

// opponentSums returns the per-opponent sums of step 2: the weighted outcome
// surprises and the estimated variance of the player's strength.
func opponentSums(r float64, opponents []Skill, outcomes []rating.Outcome) (deltaSum, dSquared float64) {
	information := 0.0

	for j, opponent := range opponents {
		gJ := gOf(opponent.Deviation)
		e := expectedOf(r, opponent.Rating, gJ)
		deltaSum += gJ * (outcomes[j].Points() - e)
		information += gJ * gJ * e * (1 - e)
	}

	return deltaSum, 1 / (q * q * information)
}

// expectedScores returns each side's expected score per game of the round
// robin where every side plays every other once: the sum of the paper's E
// over the other sides, divided by the number of opponents, which is one
// fewer than the number of sides.
func expectedScores(skills []Skill) []float64 {
	gs := make([]float64, len(skills))
	for i, skill := range skills {
		gs[i] = gOf(skill.Deviation)
	}

	scores := make([]float64, len(skills))
	for i := range skills {
		for j := range skills {
			if j == i {
				continue
			}

			scores[i] += expectedOf(skills[i].Rating, skills[j].Rating, gs[j])
		}

		scores[i] /= float64(len(skills) - 1)
	}

	return scores
}

// gOf returns g(RD) of the paper, the weight of a game against an uncertain opponent.
func gOf(rd float64) float64 {
	return 1 / math.Sqrt(1+3*q*q*rd*rd/(math.Pi*math.Pi))
}

// expectedOf returns E(s|r, rJ, RDJ), the expected score before the game is played.
func expectedOf(r, rJ, gJ float64) float64 {
	return 1 / (1 + math.Pow(10, -gJ*(r-rJ)/scale))
}

// idleDeviation applies step 1b over periods rating periods without
// competition: the deviation grows by c each period, never past an unrated
// player's deviation and never under the paper's recommended floor.
func idleDeviation(deviation, c, periods float64) float64 {
	grown := math.Sqrt(deviation*deviation + c*c*periods)

	return math.Min(math.Max(grown, minDeviation), maxDeviation)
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

// checkSkill validates one skill: finite rating, finite positive deviation.
func checkSkill(s Skill) error {
	if !finite(s.Rating) || !finite(s.Deviation) {
		return fmt.Errorf("%w: rating %v, deviation %v", rating.ErrNonFiniteSkill, s.Rating, s.Deviation)
	}

	if s.Deviation <= 0 {
		return fmt.Errorf("%w: deviation is %v", ErrInvalidOption, s.Deviation)
	}

	return nil
}

// finite reports whether v is a usable number: neither NaN nor infinite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
