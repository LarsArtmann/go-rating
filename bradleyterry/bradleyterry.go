// Package bradleyterry implements the Bradley-Terry model (Bradley and
// Terry 1952) fitted with Hunter's minorization-maximization algorithm
// (Hunter 2004, section 2): from counted pairwise comparisons it estimates
// worths whose ratios are the odds of one competitor beating another.
package bradleyterry

import (
	"errors"
	"fmt"
	"math"
)

const (
	startWorth           = 1.0       // worth every competitor starts the iteration at
	defaultTolerance     = 1e-10     // largest relative worth change still called converged
	defaultMaxIterations = 1000      // MM updates a fit runs at most
	eloOrigin            = 1500.0    // Elo rating of an ability of zero
	eloSpan         = 400.0     // Elo difference worth a tenfold ratio of worths
	eloBaseLog      = math.Ln10 // natural logarithm of the base of the Elo scale
)

var (
	// ErrInvalidOption is returned when an option sets an unusable value.
	ErrInvalidOption = errors.New("bradleyterry: invalid option")
	// ErrSelfComparison is returned when a competitor was compared with itself.
	ErrSelfComparison = errors.New("bradleyterry: a competitor was compared with itself")
	// ErrNoGames is returned when the dataset holds no games.
	ErrNoGames = errors.New("bradleyterry: the dataset holds no games")
	// ErrDisconnected is returned when the comparison graph is not connected.
	ErrDisconnected = errors.New("bradleyterry: the comparison graph is not connected")
	// ErrMissingSkill is returned when a competitor of the dataset has no skill.
	ErrMissingSkill = errors.New("bradleyterry: a competitor of the dataset has no skill")
	// ErrNoFiniteEstimate is returned when a competitor never wins or never loses.
	ErrNoFiniteEstimate = errors.New(
		"bradleyterry: a competitor that never wins or never loses has no finite maximum-likelihood ability",
	)
	// ErrNoConvergence is returned when the fit reaches its iteration limit.
	ErrNoConvergence = errors.New("bradleyterry: the fit did not converge")
)

// Dataset counts the pairwise comparisons behind a fit.
type Dataset[K comparable] struct {
	counts      map[K]map[K]int // wins of the key competitor over each loser; one row per competitor ever seen
	competitors []K             // competitors in first-seen order
	games       int             // comparisons recorded so far
	broken      bool            // a competitor was compared with itself
}

// NewDataset returns an empty Dataset ready to record comparisons.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		counts:      make(map[K]map[K]int),
		competitors: nil,
		games:       0,
		broken:      false,
	}
}

// Add records one comparison that winner won over loser. Comparing a
// competitor with itself is counted but flagged for Fit to reject.
func (d *Dataset[K]) Add(winner, loser K) {
	d.firstSeen(winner)
	d.firstSeen(loser)
	d.broken = d.broken || winner == loser
	d.counts[winner][loser]++
	d.games++
}

// firstSeen gives a competitor an empty count row the first time it turns up.
func (d *Dataset[K]) firstSeen(competitor K) {
	if d.counts == nil { // a zero-value Dataset records its first game, too
		d.counts = make(map[K]map[K]int)
	}

	if d.counts[competitor] == nil {
		d.counts[competitor] = make(map[K]int)
		d.competitors = append(d.competitors, competitor)
	}
}

// Competitors returns a copy of the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	competitors := make([]K, len(d.competitors))
	copy(competitors, d.competitors)

	return competitors
}

// Games returns the number of comparisons recorded.
func (d *Dataset[K]) Games() int {
	return d.games
}

// Skill is one competitor's Bradley-Terry strength: Ability is the natural
// logarithm of the competitor's worth.
type Skill struct {
	Ability float64 `json:"ability"`
}

// Score returns the ability.
func (s Skill) Score() float64 {
	return s.Ability
}

// WinProbability returns the chance that winner beats loser.
func WinProbability(winner, loser Skill) float64 {
	return 1 / (1 + math.Exp(loser.Ability-winner.Ability))
}

// Elo converts an ability to the Elo scale.
func Elo(s Skill) float64 {
	return eloOrigin + s.Ability*eloSpan/eloBaseLog
}

