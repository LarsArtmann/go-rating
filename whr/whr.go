// Package whr implements Whole-History Rating (Rémi Coulom, "Whole-History
// Rating: A Bayesian Rating System for Players of Time-Varying Strength",
// 2008). Every competitor has one rating per day they played, the ratings of
// one competitor random-walk from day to day, a game is a Bradley-Terry
// comparison between the two competitors' ratings of that day, and the
// ratings are the maximum a posteriori estimate over the whole history at
// once.
//
// The update follows the author's reference implementation, the C++ class
// CWHR (MIT licence, Copyright (c) 2005 Rémi Coulom), including where its
// formulas differ from the paper; it is computed in float64.
package whr

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/fit"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

const (
	// eloPerNatural converts a natural rating ln(gamma) to the Elo scale:
	// 400/ln(10).
	eloPerNatural = 400 / math.Ln10
	// referenceLinkStrength is the link strength of the reference
	// implementation that DefaultDrift corresponds to.
	referenceLinkStrength = 1000.0

	// DefaultDrift is the variance the natural rating gains per day when
	// Drift is not given, in Elo points squared: the reference
	// implementation's link strength 1000, that is 2·(400/ln 10)²/1000.
	DefaultDrift = 2 * eloPerNatural * eloPerNatural / referenceLinkStrength
	// DefaultIterations is the number of passes Fit runs when Iterations is
	// not given.
	DefaultIterations = 200
	// DefaultPriorWins is the number of virtual wins (and losses) against
	// rating zero on a competitor's first day when PriorWins is not given.
	DefaultPriorWins = 0.5
)

// ErrInvalidOption is returned when an option sets an unusable value or is nil.
var ErrInvalidOption error = errorfamily.NewRejection("whr.invalid_option", "invalid option")

var _ rating.Uncertain = Skill{Rating: 0, Deviation: 0}

// Skill is one competitor's rating on one day.
type Skill struct {
	// Rating is the estimate on the Elo scale: 400·log10 of gamma.
	Rating float64 `json:"rating"`
	// Deviation is the standard deviation of the natural rating, in Elo points.
	Deviation float64 `json:"deviation"`
}

// Score returns the Elo rating.
func (s Skill) Score() float64 { return s.Rating }

// Uncertainty returns the standard deviation in Elo points.
func (s Skill) Uncertainty() float64 { return s.Deviation }

// WinProbability returns the Bradley-Terry probability that a competitor of
// the winner's rating beats one of the loser's rating on the same day.
func WinProbability(winner, loser Skill) float64 {
	return 1 / (1 + math.Pow(eloBase, (loser.Rating-winner.Rating)/eloScaleSpan))
}

// settings holds what the options of Fit configure.
type settings struct {
	drift      float64 // w squared: variance the natural rating gains per day, in Elo points squared
	iterations int     // passes over all competitors
	priorWins  float64 // virtual wins and losses against rating zero on a first day
}

// Option changes one setting of a fit.
type Option func(*settings) error

// setter returns an Option that applies a change to the settings.
func setter(apply func(*settings)) Option {
	return func(s *settings) error {
		apply(s)

		return nil
	}
}

// Drift returns an Option that sets w squared: the variance the natural
// rating gains per day, in Elo points squared. It must be finite and positive.
func Drift(variance float64) Option {
	return setter(func(s *settings) { s.drift = variance })
}

// Iterations returns an Option that sets the number of passes over all
// competitors. It must be positive.
func Iterations(count int) Option {
	return setter(func(s *settings) { s.iterations = count })
}

// PriorWins returns an Option that sets the virtual wins, and as many virtual
// losses, against rating zero on a competitor's first day; finite, not negative.
func PriorWins(count float64) Option {
	return setter(func(s *settings) { s.priorWins = count })
}

// validate rejects a setting the fit cannot use.
func (s settings) validate() error {
	if !mathx.Finite(s.drift) || s.drift <= 0 {
		return errorcontext.Of(ErrInvalidOption, "drift is %v, it must be finite and positive", s.drift)
	}

	if s.iterations <= 0 {
		return errorcontext.Of(ErrInvalidOption, "iterations is %d, it must be positive", s.iterations)
	}

	if !mathx.Finite(s.priorWins) || s.priorWins < 0 {
		return errorcontext.Of(ErrInvalidOption, "prior wins is %v, it must be finite and not negative", s.priorWins)
	}

	return nil
}

// newSettings returns the default settings with the options applied in
// order. A nil option or a setting the fit cannot use is an error wrapping
// ErrInvalidOption, and the error of an option is returned as it is.
func newSettings(options []Option) (settings, error) {
	config := settings{drift: DefaultDrift, iterations: DefaultIterations, priorWins: DefaultPriorWins}

	for i, option := range options {
		if option == nil {
			return settings{}, errorcontext.NilOption(ErrInvalidOption, i)
		}

		if err := option(&config); err != nil {
			return settings{}, err
		}
	}

	if err := config.validate(); err != nil {
		return settings{}, err
	}

	return config, nil
}

// Ratings is the result of a fit: one rating per competitor and played day.
// It shares nothing with the dataset, which may be changed or reused after
// Fit without affecting the result.
type Ratings[K comparable] struct {
	index     map[K]int // position of every competitor, in the order of the fitted history
	history   *model    // the fitted nodes
	logLikeli float64   // log-likelihood relative to every rating being zero
}

// Fit rates every game of data at once. The options apply in order on top of
// the defaults, and none may be nil; a dataset without games, an unusable
// option or a nil one is an error wrapping ErrNoGames or ErrInvalidOption.
func Fit[K comparable](data *Dataset[K], options ...Option) (*Ratings[K], error) {
	config, err := newSettings(options)
	if err != nil {
		return nil, err
	}

	if err := rejectNoGames(data); err != nil {
		return nil, err
	}

	return newRatings(data, config), nil
}

// rejectNoGames returns the rejection of a dataset without games, a nil one
// or an empty one, and nil when the dataset holds a game.
func rejectNoGames[K comparable](data *Dataset[K]) error {
	switch {
	case data == nil:
		return errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset is nil, so there is nothing to estimate; "+
				"record at least one game with AddGame first")
	case len(data.games) == 0:
		return errorcontext.Of(ErrNoGames,
			"no games to fit: the dataset holds 0 competitors and 0 games, "+
				"so there is nothing to estimate; record at least one game with AddGame first")
	}

	return nil
}

// newRatings fits every game of data with the settings and returns the
// result: the fitted history, its log-likelihood and the position of every
// competitor.
func newRatings[K comparable](data *Dataset[K], config settings) *Ratings[K] {
	history := buildModel(data.orderedGames(), data.orderedCompetitors())
	history.configure(config)
	history.iterate(config.iterations)
	history.computeVariances()

	return &Ratings[K]{
		index:     fit.Positions(data.orderedCompetitors()),
		history:   history,
		logLikeli: history.logLikelihood(),
	}
}

// linkStrength returns L = 2·s²/w², the number of virtual games of a link
// between two consecutive days.
func (s settings) linkStrength() float64 {
	return 2 * eloPerNatural * eloPerNatural / s.drift
}

// skill returns the node's rating and deviation on the Elo scale.
func (m *model) skill(idx int) Skill {
	n := &m.nodes[idx]

	return Skill{Rating: eloPerNatural * math.Log(n.gamma), Deviation: eloPerNatural * math.Sqrt(n.variance)}
}

// between returns the skill on a day between two consecutive played days.
func (m *model) between(earlier, later *node, day int) Skill {
	span := float64(later.day - earlier.day)
	weight := float64(day-earlier.day) / span
	mean := (1-weight)*math.Log(earlier.gamma) + weight*math.Log(later.gamma)
	before, after := span-weight*span, weight*span
	variance := weight*before*m.drift + (before*before*earlier.variance+after*after*later.variance)/(span*span)

	return Skill{Rating: eloPerNatural * mean, Deviation: eloPerNatural * math.Sqrt(variance)}
}

// Days returns the days the player played, ascending; nil for an unknown player.
func (r *Ratings[K]) Days(player K) []int {
	chain := r.chain(player)
	if chain == nil {
		return nil
	}

	days := make([]int, len(chain))

	for i, idx := range chain {
		days[i] = r.history.nodes[idx].day
	}

	return days
}

// On returns the player's skill on day, and true only on a day the player
// played.
func (r *Ratings[K]) On(player K, day int) (Skill, bool) {
	for _, idx := range r.chain(player) {
		if r.history.nodes[idx].day == day {
			return r.history.skill(idx), true
		}
	}

	return Skill{Rating: 0, Deviation: 0}, false
}

// At returns the player's skill on any day. Between two played days the mean
// is linear in the natural rating and the variance is that of the Wiener
// process (appendix C of the paper, the two days treated as independent);
// before the first and after the last played day the skill is constant.
func (r *Ratings[K]) At(player K, day int) (Skill, bool) {
	chain := r.chain(player)
	if len(chain) == 0 {
		return Skill{Rating: 0, Deviation: 0}, false
	}

	nodes := r.history.nodes
	if day <= nodes[chain[0]].day {
		return r.history.skill(chain[0]), true
	}

	for i := range chain[:len(chain)-1] {
		earlier, later := &nodes[chain[i]], &nodes[chain[i+1]]
		if day < later.day {
			return r.history.between(earlier, later, day), true
		}
	}

	return r.history.skill(chain[len(chain)-1]), true
}

// LogLikelihood returns the log-likelihood of the fitted ratings relative to
// every rating being zero.
func (r *Ratings[K]) LogLikelihood() float64 { return r.logLikeli }

// chain returns the player's nodes in ascending day order; nil for an unknown
// player.
func (r *Ratings[K]) chain(player K) []int {
	position, known := r.index[player]
	if !known {
		return nil
	}

	return r.history.chain(r.history.firstNodes[position])
}
