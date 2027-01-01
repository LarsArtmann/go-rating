// Package elo implements the classic Elo rating system (Arpad Elo, 1978): a
// zero-sum duel update on a scale where the 400-point class interval makes a
// one-interval lead worth ten elevenths of the points, plus a predictor for
// round-robin matches of any number of sides.
package elo

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/duel"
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
	// duelSides is the number of sides of a duel, the only match the
	// predictor answers with a home side.
	duelSides = 2
)

// ErrInvalidOption is returned by New when an option sets a value the Elo
// system cannot use, or when an option is nil, and by every method of the
// zero value of a system.
var ErrInvalidOption error = errorfamily.NewRejection("elo.invalid_option", "invalid option")

// ErrOverflow is returned by Duel when the update overflowed for the given
// skills: a posterior rating is not finite. Two zero skills come back with it.
var ErrOverflow error = errorfamily.NewRejection("elo.overflow", "the update overflowed for the given skills")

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
// with any number of sides through rating.Pairwise. A system comes from New
// or Default; Duel, Rate and ExpectedScore reject the zero value with an
// error wrapping ErrInvalidOption. The K factor, its schedule of bands and
// the rating floor are settings of the system, so the zero value stays
// comparable and a system without them rates as the classic update does.
type Elo struct {
	k             float64
	initial       float64
	homeAdvantage float64
	floor         float64
	hasFloor      bool
	bands         [maxBands]Band
	bandCount     int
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
// finite, a floor must be finite and below the initial rating, and a schedule
// band must have a finite lower bound and a positive K factor with the bands
// ordered by that bound. No option may be nil. Anything else is an error
// wrapping ErrInvalidOption that names the offending value or option.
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
	return &Elo{
		k:             defaultK,
		initial:       defaultRating,
		homeAdvantage: defaultAdvantage,
		floor:         0,
		hasFloor:      false,
		bands:         [maxBands]Band{},
		bandCount:     0,
	}
}

// Newcomer returns the skill of a competitor with no history. A nil pointer
// answers the zero skill, as the zero value does.
func (e *Elo) Newcomer() Skill {
	if e == nil {
		return Skill{Rating: 0}
	}

	return Skill{Rating: e.initial}
}

// Duel returns both skills after a played against b and finished with
// outcome, seen from a's side, with a as the home side. Each side moves by
// its own K factor, the K of the band its prior rating sits in, so the
// update is zero-sum exactly while both sides keep one K factor, and a
// rating floor holds a posterior at the floor before the update is checked.
// The results are never rounded. A posterior rating that is not finite means
// the update overflowed: Duel then returns two zero skills and an error
// wrapping ErrOverflow that names the side and its rating. The zero value of
// a system is an error wrapping ErrInvalidOption, a skill whose rating is
// not finite one wrapping rating.ErrInvalidSkill, and an outcome other than
// win, draw or loss one wrapping rating.ErrUnsupported.
func (e *Elo) Duel(a, b Skill, outcome rating.Outcome) (Skill, Skill, error) {
	if err := e.check([]Skill{a, b}); err != nil {
		return Skill{}, Skill{}, err
	}

	if err := duel.CheckOutcome(outcome); err != nil {
		return Skill{}, Skill{}, err
	}

	points := outcome.Points()
	expected := expectedOf(a.Rating, b.Rating, e.homeAdvantage)
	a = Skill{Rating: a.Rating + e.kOf(a.Rating)*(points-expected)}
	b = Skill{Rating: b.Rating + e.kOf(b.Rating)*((winPoints-points)-(winPoints-expected))}
	a, b = e.flooredOf(a, b)

	if err := checkPosterior([]Skill{a, b}); err != nil {
		return Skill{}, Skill{}, err
	}

	return a, b, nil
}

// Rate returns the posterior skills after the sides with the given prior
// skills finished the match described by m: the match is replayed as one duel
// per ordered pair of sides in rank order, so matches with any number of
// sides are rated; in every duel the side with the lower input index is the
// home side. The inputs are never modified and the results keep the
// input order. The zero value of a system and a skill with a rating that is
// not finite are rejected first, the skill naming its side, and a duel whose
// posterior rating is not finite is an error wrapping ErrOverflow.
func (e *Elo) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	return duel.RatePairwise(e, skills, m, e.check)
}

// ExpectedScore returns, for each side, its expected score from playing
// every other side once: with exactly two sides the first side is the home
// side exactly as in Duel and enjoys the home advantage, while the second
// gets one minus its expected score; with more than two sides the value is
// the average of the side's pairwise expected scores over those games, so
// it uses no home advantage and the values need not sum to one. The zero
// value of a system, fewer than two sides or a skill with a rating that is
// not finite is an error.
func (e *Elo) ExpectedScore(skills []Skill) ([]float64, error) {
	if err := e.check(skills); err != nil {
		return nil, err
	}

	if len(skills) == duelSides {
		home := expectedOf(skills[0].Rating, skills[1].Rating, e.homeAdvantage)

		return []float64{home, winPoints - home}, nil
	}

	return duel.ExpectedScores(skills, expectedAgainst), nil
}

// expectedOf returns the expected score of a side rated aRating against a
// side rated bRating while the first side enjoys advantage.
func expectedOf(aRating, bRating, advantage float64) float64 {
	gap := (bRating - (aRating + advantage)) / classInterval

	return winPoints / (winPoints + math.Pow(scaleBase, gap))
}

// expectedAgainst returns the expected score of a side against another when
// neither is at home.
func expectedAgainst(side, other Skill) float64 {
	return expectedOf(side.Rating, other.Rating, defaultAdvantage)
}

// check rejects the zero value of the system and a skill Elo cannot rate,
// naming the side of the skill.
func (e *Elo) check(skills []Skill) error {
	if err := duel.CheckSystem(e, ErrInvalidOption); err != nil {
		return err
	}

	return duel.CheckSides(skills, checkSkill)
}

// checkSkill validates one skill: a finite rating.
func checkSkill(skill Skill) error {
	if !mathx.Finite(skill.Rating) {
		return errorcontext.Of(rating.ErrInvalidSkill, "rating is %v, it must be finite", skill.Rating)
	}

	return nil
}

// checkPosterior rejects the skills the update produced when one of their
// ratings is not finite: the update overflowed, so the error wraps ErrOverflow
// and names the side and the rating it came out as.
func checkPosterior(skills []Skill) error {
	for side, skill := range skills {
		if !mathx.Finite(skill.Rating) {
			return errorcontext.Of(ErrOverflow, "side %d came out as rating %v, but a rating must be finite",
				side, skill.Rating)
		}
	}

	return nil
}
