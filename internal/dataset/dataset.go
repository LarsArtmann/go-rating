// Package dataset provides a shared Dataset type for all batch models.
//
// It unifies the dataset types of Bradley-Terry, Davidson and Plackett-Luce
// into a single struct that carries every field any model needs.
package dataset

import (
	"slices"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/plackettluce"
)

// Dataset is a dataset of recorded results for any batch model.
//
// Only one of its sub-fields is active per model:
//
//   - BT and Davidson use counts, games and broken (and Davidson also uses ties and tieCount).
//   - Plackett-Luce uses numbers and rankings.
//
// A zero value is usable for the first call to its Add or AddRanking method
// — those methods lazily initialise the maps they need.
type Dataset[K comparable] struct {
	competitors []K
	counts      map[K]map[K]int
	ties        map[K]map[K]int
	numbers     map[K]int
	rankings    [][]int
	games       int
	tieCount    int
	broken      bool
}

// NewDataset returns an empty dataset.
func NewDataset[K comparable]() *Dataset[K] {
	return &Dataset[K]{
		competitors: nil,
		counts:      make(map[K]map[K]int),
		ties:        make(map[K]map[K]int),
		numbers:     make(map[K]int),
		rankings:    nil,
		games:       0,
		tieCount:    0,
		broken:      false,
	}
}

// Competitors returns the competitors in first-seen order.
func (d *Dataset[K]) Competitors() []K {
	return slices.Clone(d.competitors)
}

// Games returns the number of comparisons recorded so far.
func (d *Dataset[K]) Games() int {
	return d.games
}

// Add records a comparison between winner and loser.
//
// A zero-value Dataset is usable — the first call initialises counts.
func (d *Dataset[K]) Add(winner, loser K) {
	if d.counts == nil {
		d.counts = make(map[K]map[K]int)
		d.ties = make(map[K]map[K]int)
	}

	d.firstSeen(winner)
	d.firstSeen(loser)
	d.broken = d.broken || winner == loser
	d.counts[winner][loser]++
	d.games++
}

// AddTie records a tie between a and b.
func (d *Dataset[K]) AddTie(a, b K) {
	d.firstSeen(a)
	d.firstSeen(b)
	d.broken = d.broken || a == b
	d.ties[a][b]++
	d.ties[b][a]++
	d.games, d.tieCount = d.games+1, d.tieCount+1
}

// Rankings returns the number of rankings recorded so far.
func (d *Dataset[K]) Rankings() int {
	return len(d.rankings)
}

// AddRanking records a ranking of competitors from best to worst.
func (d *Dataset[K]) AddRanking(order []K) error {
	if err := checkRanking(order); err != nil {
		return err
	}

	if d.numbers == nil {
		d.numbers = make(map[K]int)
	}

	ranking := make([]int, len(order))
	for i, competitor := range order {
		if _, seen := d.numbers[competitor]; !seen {
			d.numbers[competitor] = len(d.competitors)
			d.competitors = append(d.competitors, competitor)
		}

		ranking[i] = d.numbers[competitor]
	}

	d.rankings = append(d.rankings, ranking)

	return nil
}

// firstSeen adds competitor to d.competitors if it has not been seen yet.
func (d *Dataset[K]) firstSeen(competitor K) {
	if d.counts == nil {
		d.counts = make(map[K]map[K]int)
		d.ties = make(map[K]map[K]int)
	}

	if d.counts[competitor] == nil {
		d.counts[competitor] = make(map[K]int)
		d.ties[competitor] = make(map[K]int)
		d.competitors = append(d.competitors, competitor)
	}
}

// checkRanking validates a ranking: at least two distinct competitors.
func checkRanking[K comparable](order []K) error {
	if len(order) < minRankingLength {
		return errorcontext.Of(plackettluce.ErrInvalidRanking, "the ranking has %s, it needs at least two",
			errorcontext.Count(len(order), "competitor"))
	}

	seen := make(map[K]bool, len(order))
	for _, competitor := range order {
		if seen[competitor] {
			return errorcontext.Of(plackettluce.ErrInvalidRanking,
				"competitor %v appears twice in the ranking, but every competitor may appear once", competitor)
		}

		seen[competitor] = true
	}

	return nil
}

const minRankingLength = 2
