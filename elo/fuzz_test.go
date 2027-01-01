// This file fuzzes Rate: every seeded and generated match must rate, reject or
// stay finite, and never panic.

package elo_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// FuzzRate feeds arbitrary ratings and outcomes into Rate: every input must
// yield either an error or two skills with finite ratings that, on finite
// inputs, agree with the outcome, and never a panic.
func FuzzRate(f *testing.F) {
	system := elo.Default()

	f.Add(1500.0, 1500.0, uint8(rating.Win))
	f.Add(1500.0, 1500.0, uint8(rating.Loss))
	f.Add(1500.0, 1500.0, uint8(rating.Draw))
	f.Add(math.NaN(), 1500.0, uint8(rating.Win))
	f.Add(1500.0, math.NaN(), uint8(rating.Loss))
	f.Add(math.Inf(1), 1500.0, uint8(rating.Draw))
	f.Add(math.Inf(-1), 1500.0, uint8(rating.Win))
	f.Add(0.0, 1500.0, uint8(rating.Win))
	f.Add(1500.0, -5.0, uint8(rating.Draw))
	f.Add(1e300, -1e300, uint8(rating.Win))
	f.Add(-1e300, 1e300, uint8(rating.Loss))

	f.Fuzz(func(t *testing.T, a, b float64, outcome uint8) {
		result := rating.Outcome(outcome)

		ranks := ranksOf(result)
		if ranks == nil {
			return // an unknown outcome has no result the posteriors could agree with
		}

		got, err := system.Rate([]elo.Skill{{Rating: a}, {Rating: b}}, rating.Match{Ranks: ranks})
		if err != nil {
			return // any rejection is acceptable
		}

		if len(got) != 2 {
			t.Fatalf("Rate(%v, %v, %v) returned %d skills, want 2", a, b, result, len(got))
		}

		checkPosteriors(t, a, b, result, got)
	})
}

// ranksOf maps an outcome to the finishing ranks of the two sides, where the
// winner has the better rank, and nil for an outcome no match can carry.
func ranksOf(result rating.Outcome) []int {
	switch result {
	case rating.Win: // side 0 won, so side 0 has the better rank
		return []int{0, 1}
	case rating.Draw:
		return []int{0, 0}
	case rating.Loss:
		return []int{1, 0}
	default:
		return nil
	}
}

// checkPosteriors asserts the posterior ratings of a rated match: both stay
// finite, and, on finite inputs, agree with the outcome.
func checkPosteriors(t *testing.T, a, b float64, result rating.Outcome, got []elo.Skill) {
	t.Helper()

	for side, posterior := range got {
		if !mathx.Finite(posterior.Rating) {
			t.Fatalf(
				"Rate(%v, %v, %v) side %d is %v, want finite ratings",
				a, b, result, side, posterior.Rating,
			)
		}
	}

	if !mathx.Finite(a) || !mathx.Finite(b) {
		return // only finite inputs carry an ordering the posteriors must agree with
	}

	if result == rating.Draw {
		if a == b && got[0].Rating != got[1].Rating {
			t.Fatalf(
				"Rate(%v, %v, %v) = %v, %v, want equal skills to stay equal on a draw",
				a, b, result, got[0].Rating, got[1].Rating,
			)
		}

		return
	}

	winner, loser := got[0].Rating, got[1].Rating
	if result == rating.Loss {
		winner, loser = got[1].Rating, got[0].Rating
	}

	if a == b {
		if winner < loser {
			t.Fatalf(
				"Rate(%v, %v, %v) = %v, %v, want equal skills to move toward the outcome",
				a, b, result, got[0].Rating, got[1].Rating,
			)
		}

		return
	}

	winnerPrior, loserPrior := a, b
	if result == rating.Loss {
		winnerPrior, loserPrior = b, a
	}

	if winner < winnerPrior || loser > loserPrior {
		t.Fatalf(
			"Rate(%v, %v, %v) = %v, %v, want ratings to move toward the outcome",
			a, b, result, got[0].Rating, got[1].Rating,
		)
	}
}

// fuzzFloor is the rating floor the floored fuzz target rates with.
const fuzzFloor = 100.0

// FuzzRate_Floored feeds arbitrary ratings and outcomes into a floored Rate:
// every input must yield either an error or two skills whose ratings are
// finite and never below the floor, and never a panic.
func FuzzRate_Floored(f *testing.F) {
	system, err := elo.New(elo.K(32), elo.Floor(fuzzFloor))
	if err != nil {
		f.Fatalf("New(K(32), Floor(%v)) error: %v", fuzzFloor, err)
	}

	f.Add(1500.0, 1500.0, uint8(rating.Win))
	f.Add(1500.0, 1500.0, uint8(rating.Loss))
	f.Add(120.0, 120.0, uint8(rating.Loss))
	f.Add(110.0, 110.0, uint8(rating.Draw))
	f.Add(math.NaN(), 1500.0, uint8(rating.Win))
	f.Add(1500.0, math.Inf(-1), uint8(rating.Loss))
	f.Add(math.Inf(1), 1500.0, uint8(rating.Draw))
	f.Add(-1e300, 1e300, uint8(rating.Win))
	f.Add(1e300, -1e300, uint8(rating.Loss))
	f.Add(1.7e308, math.MaxFloat64, uint8(rating.Win))
	f.Add(-1.7e308, -1.7e308, uint8(rating.Loss))

	f.Fuzz(func(t *testing.T, a, b float64, outcome uint8) {
		result := rating.Outcome(outcome)

		ranks := ranksOf(result)
		if ranks == nil {
			return // an unknown outcome has no result the posteriors could agree with
		}

		got, err := system.Rate([]elo.Skill{{Rating: a}, {Rating: b}}, rating.Match{Ranks: ranks})
		if err != nil {
			return // any rejection is acceptable
		}

		if len(got) != 2 {
			t.Fatalf("Rate(%v, %v, %v) returned %d skills, want 2", a, b, result, len(got))
		}

		checkFlooredPosteriors(t, a, b, result, got)
	})
}

// checkFlooredPosteriors asserts the posterior ratings of a floored rated
// match: both stay finite and never below the floor, whatever the priors.
func checkFlooredPosteriors(t *testing.T, a, b float64, result rating.Outcome, got []elo.Skill) {
	t.Helper()

	for side, posterior := range got {
		if !mathx.Finite(posterior.Rating) || posterior.Rating < fuzzFloor {
			t.Fatalf(
				"Rate(%v, %v, %v) side %d is %v, want a finite rating of at least %v",
				a, b, result, side, posterior.Rating, fuzzFloor,
			)
		}
	}
}

// FuzzRate_Scheduled feeds arbitrary ratings and outcomes into a scheduled
// Rate: every input must yield either an error or two skills whose ratings
// move toward the outcome as the plain update's do, and never a panic.
func FuzzRate_Scheduled(f *testing.F) {
	system, err := elo.New(elo.K(32), elo.Schedule(elo.Band{From: 1500, K: 10}))
	if err != nil {
		f.Fatalf("New(K(32), Schedule(...)) error: %v", err)
	}

	f.Add(1500.0, 1500.0, uint8(rating.Win))
	f.Add(1500.0, 1500.0, uint8(rating.Loss))
	f.Add(1500.0, 1500.0, uint8(rating.Draw))
	f.Add(1510.0, 1490.0, uint8(rating.Loss))
	f.Add(1490.0, 1510.0, uint8(rating.Draw))
	f.Add(math.NaN(), 1500.0, uint8(rating.Win))
	f.Add(math.Inf(1), 1500.0, uint8(rating.Draw))
	f.Add(0.0, 1500.0, uint8(rating.Win))
	f.Add(1500.0, -5.0, uint8(rating.Draw))
	f.Add(1e300, -1e300, uint8(rating.Win))
	f.Add(-1e300, 1e300, uint8(rating.Loss))

	f.Fuzz(func(t *testing.T, a, b float64, outcome uint8) {
		result := rating.Outcome(outcome)

		ranks := ranksOf(result)
		if ranks == nil {
			return // an unknown outcome has no result the posteriors could agree with
		}

		got, err := system.Rate([]elo.Skill{{Rating: a}, {Rating: b}}, rating.Match{Ranks: ranks})
		if err != nil {
			return // any rejection is acceptable
		}

		if len(got) != 2 {
			t.Fatalf("Rate(%v, %v, %v) returned %d skills, want 2", a, b, result, len(got))
		}

		checkPosteriors(t, a, b, result, got)
	})
}
