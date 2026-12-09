// Package elo implements the classic Elo rating system (Arpad Elo, 1978): a
// zero-sum duel update on a scale where the 400-point class interval makes a
// one-interval lead worth ten elevenths of the points, plus a predictor for
// round-robin matches of any number of sides.
package elo

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// Named constants of the Elo system, so the formulas below carry no magic
// numbers.
const (
	// classInterval is the scale divisor: a rating gap of one class interval
	// makes the stronger side's expected score ten elevenths.
	classInterval = 400.0
	// scaleBase is the base of the exponential in the expected-score formula.
	scaleBase = 10.0
	// winPoints is what a win is worth on the usual 0, 0.5, 1 points scale;
	// every complement in the update and prediction formulas uses it.
	winPoints = 1.0
	// defaultK is the classic K factor, the biggest one-duel rating change.
	defaultK = 32.0
	// defaultRating is where a competitor with no history starts.
	defaultRating = 1500.0
	// defaultAdvantage is the home bonus of the classic system: none.
	defaultAdvantage = 0.0
	// minSides is the fewest sides a rated or predicted match can have.
	minSides = 2
)

// ErrInvalidOption is returned by New when an option sets a value the Elo
// system cannot use, or when an option is nil.
var ErrInvalidOption error = errorfamily.NewRejection("elo.invalid_option", "invalid option")

// Skill is one competitor's Elo rating.
type Skill struct {
	// Rating is the strength estimate on the Elo scale.
	Rating float64 `json:"rating"`
}

// Score returns the rating.
func (s Skill) Score() float64 {
	return s.Rating
}

// Elo is the classic Elo rating system: it rates duels directly and matches
// with any number of sides through rating.Pairwise.
type Elo struct {
	k             float64
	initial       float64
	homeAdvantage float64
}

// Option changes one setting of an Elo system while New builds it.
type Option func(*Elo) error

// K returns an Option that sets the K factor, the biggest rating change one
// duel can cause.
func K(k float64) Option {
	return func(e *Elo) error {
		e.k = k

		return nil
	}
}

// Initial returns an Option that sets the rating a Newcomer starts from.
func Initial(rating float64) Option {
	return func(e *Elo) error {
		e.initial = rating

		return nil
	}
}

// HomeAdvantage returns an Option that sets the rating bonus the home side
// enjoys while its expected score is computed.
func HomeAdvantage(advantage float64) Option {
	return func(e *Elo) error {
		e.homeAdvantage = advantage

		return nil
	}
}

// New returns an Elo system configured by the options in order on top of
// Default's settings, and validates the result afterwards: K must be finite
// and greater than zero, the initial rating and the home advantage must be
// finite, and no option may be nil. Anything else is an error wrapping
// ErrInvalidOption that names the offending value or option.
func New(options ...Option) (*Elo, error) {
	system := Default()

	for position, option := range options {
		if option == nil {
			return nil, errorcontext.NilOption(ErrInvalidOption, position)
		}

		if err := option(system); err != nil {
			return nil, err
		}
	}

	if err := system.validate(); err != nil {
		return nil, err
	}

	return system, nil
}

// Default returns an Elo system with the classic settings: K factor 32,
// initial rating 1500 and home advantage 0.
func Default() *Elo {
	return &Elo{k: defaultK, initial: defaultRating, homeAdvantage: defaultAdvantage}
}

// validate rejects a configuration Elo cannot rate with.
func (e *Elo) validate() error {
	if !mathx.Finite(e.k) || e.k <= 0 {
		return errorcontext.Of(ErrInvalidOption, "k is %v, it must be finite and positive", e.k)
	}

	if !mathx.Finite(e.initial) {
		return errorcontext.Of(ErrInvalidOption, "initial rating is %v, it must be finite", e.initial)
	}

	if !mathx.Finite(e.homeAdvantage) {
		return errorcontext.Of(ErrInvalidOption, "home advantage is %v, it must be finite", e.homeAdvantage)
	}

	return nil
}

// Newcomer returns the skill of a competitor with no history.
func (e *Elo) Newcomer() Skill {
	return Skill{Rating: e.initial}
}

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side, with a as the home side. The update is
// zero-sum and the results are never rounded. A non-finite rating or an
// outcome other than win, draw or loss is rejected with one of the rating
// package's errors.
func (e *Elo) Duel(a, b Skill, outcome rating.Outcome) (Skill, Skill, error) {
	if err := checkRatings(a, b); err != nil {
		return Skill{}, Skill{}, err
	}

	if outcome != rating.Win && outcome != rating.Draw && outcome != rating.Loss {
		return Skill{}, Skill{}, errorcontext.Of(rating.ErrUnsupported,
			"outcome is %d, it must be Win, Draw or Loss", outcome)
	}

	points := outcome.Points()
	expected := expectedOf(a.Rating, b.Rating, e.homeAdvantage)
	a = Skill{Rating: a.Rating + e.k*(points-expected)}
	b = Skill{Rating: b.Rating + e.k*((winPoints-points)-(winPoints-expected))}

	return a, b, nil
}

// Rate returns the posterior skills after the sides with the given prior
// skills finished the match described by m: the match is replayed as one duel
// per ordered pair of sides in rank order, so matches with any number of
// sides are rated. The inputs are never modified and the results keep the
// input order. A skill with a non-finite rating is rejected first, naming
// its side.
func (e *Elo) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	if err := checkRatings(skills...); err != nil {
		return nil, err
	}

	rated, err := rating.Pairwise(e).Rate(skills, m)
	if err != nil {
		return nil, err
	}

	return rated, nil
}

// ExpectedScore returns, for each side, its expected score from playing
// every other side once: with exactly two sides the first side is the home
// side exactly as in Duel and enjoys the home advantage, while the second
// gets one minus its expected score; with more than two sides the value is
// the average of the side's pairwise expected scores over those games, so
// it uses no home advantage and the values need not sum to one. Fewer than
// two sides or a non-finite rating is rejected with one of the rating
// package's errors.
func (e *Elo) ExpectedScore(skills []Skill) ([]float64, error) {
	if len(skills) < minSides {
		return nil, errorcontext.Of(rating.ErrTooFewSides, "the match has %s, it needs at least two",
			errorcontext.Count(len(skills), "side"))
	}

	if err := checkRatings(skills...); err != nil {
		return nil, err
	}

	if len(skills) == minSides {
		home := expectedOf(skills[0].Rating, skills[1].Rating, e.homeAdvantage)

		return []float64{home, winPoints - home}, nil
	}

	return roundRobinAverages(skills), nil
}

// expectedOf returns the expected score of a side rated aRating against a
// side rated bRating while the first side enjoys advantage.
func expectedOf(aRating, bRating, advantage float64) float64 {
	gap := (bRating - (aRating + advantage)) / classInterval

	return winPoints / (winPoints + math.Pow(scaleBase, gap))
}

// roundRobinAverages returns each side's expected score from a round robin
// where every side plays every other once and no side is at home: the sum
// of its pairwise expected scores divided by its number of opponents.
func roundRobinAverages(skills []Skill) []float64 {
	averages := make([]float64, len(skills))

	opponents := len(skills) - 1 // every side plays every other once
	for i := range skills {
		for j := range skills {
			if j == i {
				continue
			}

			averages[i] += expectedOf(skills[i].Rating, skills[j].Rating, defaultAdvantage)
		}

		averages[i] /= float64(opponents)
	}

	return averages
}

// checkRatings rejects any skill whose rating is not finite, naming its side.
func checkRatings(skills ...Skill) error {
	for side, skill := range skills {
		if !mathx.Finite(skill.Rating) {
			return errorcontext.Of(
				rating.ErrNonFiniteSkill,
				"side %d has rating %v, it must be finite",
				side,
				skill.Rating,
			)
		}
	}

	return nil
}
