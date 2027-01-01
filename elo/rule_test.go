package elo

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestNew_Rules extends the rejections of New to the floor and the schedule:
// every rule value Elo cannot use is rejected with an error wrapping
// ErrInvalidOption, and a system with a floor below the initial rating and
// ordered bands is built.
func TestNew_Rules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		option Option
	}{
		{"NaN floor", Floor(math.NaN())},
		{"infinite floor", Floor(math.Inf(1))},
		{"floor at the initial rating", Floor(1500)},
		{"floor above the initial rating", Floor(1600)},
		{"NaN band lower bound", Schedule(Band{From: math.NaN(), K: 10})},
		{"infinite band lower bound", Schedule(Band{From: math.Inf(-1), K: 10})},
		{"zero band K", Schedule(Band{From: 2400, K: 0})},
		{"negative band K", Schedule(Band{From: 2400, K: -10})},
		{"NaN band K", Schedule(Band{From: 2400, K: math.NaN()})},
		{"band at the band before it", Schedule(Band{From: 1600, K: 20}, Band{From: 1600, K: 10})},
		{"band below the band before it", Schedule(Band{From: 2400, K: 10}, Band{From: 1600, K: 20})},
		{"too many bands", Schedule(tooManyRulesBands()...)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if _, err := New(test.option); !errors.Is(err, ErrInvalidOption) {
				t.Errorf("New(%s) error = %v, want an error wrapping ErrInvalidOption", test.name, err)
			}
		})
	}

	t.Run("floor and schedule together", func(t *testing.T) {
		t.Parallel()

		system, err := New(K(20), Schedule(Band{From: 2400, K: 10}), Floor(1000))
		if err != nil {
			t.Fatalf("New(K(20), Schedule(...), Floor(1000)) error: %v", err)
		}

		if got := system.Newcomer().Rating; got != 1500 {
			t.Errorf("Newcomer rating = %v, want the untouched initial 1500", got)
		}
	})
}

// tooManyRulesBands builds one band more than a schedule can hold, all of
// them valid, so only the count is wrong.
func tooManyRulesBands() []Band {
	bands := make([]Band, maxBands+1)
	for i := range bands {
		bands[i] = Band{From: float64(i) * 100, K: 10}
	}

	return bands
}

// TestDuel_Floor pins the duels a rating floor changes: a posterior below the
// floor comes back at the floor, a posterior at the floor stays there, and a
// posterior the floor rescues from the overflow is an ordinary skill.
func TestDuel_Floor(t *testing.T) {
	t.Parallel()

	t.Run("at the floor", func(t *testing.T) {
		t.Parallel()

		system, err := New(Floor(1484))
		if err != nil {
			t.Fatalf("New(Floor(1484)) error: %v", err)
		}

		// 1500 + 32*(1-0.5) = 1516 and 1500 + 32*(0-0.5) = 1484, at the
		// floor, so the loser stays there and the update stays zero-sum.
		checkDuel(t, system, skill(1500), skill(1500), rating.Win, 1516, 1484, 3000)
	})

	t.Run("below the floor", func(t *testing.T) {
		t.Parallel()

		system, err := New(Floor(1485))
		if err != nil {
			t.Fatalf("New(Floor(1485)) error: %v", err)
		}

		// The loser falls to 1484, under the floor of 1485, and comes back
		// at the floor, so the sum 1516 + 1485 = 3001 is not the input 3000.
		checkDuel(t, system, skill(1500), skill(1500), rating.Win, 1516, 1485, 3001)
	})

	t.Run("draw above the floor", func(t *testing.T) {
		t.Parallel()

		system, err := New(Floor(1485))
		if err != nil {
			t.Fatalf("New(Floor(1485)) error: %v", err)
		}

		// A draw moves nobody: both sides stay at 1500.
		checkDuel(t, system, skill(1500), skill(1500), rating.Draw, 1500, 1500, 3000)
	})

	t.Run("rescued from the overflow", func(t *testing.T) {
		t.Parallel()

		system, err := New(K(1e308), Floor(100))
		if err != nil {
			t.Fatalf("New(K(1e308), Floor(100)) error: %v", err)
		}

		// The loser falls to -1.7e308 + 1e308*(0-0.5) = -2.2e308, past the
		// smallest finite rating, and the winner rises to -1.7e308 +
		// 1e308*(1-0.5) = -1.2e308. Both sit below the floor, so both come
		// back at 100, and the duel comes back without the overflow error.
		loser, winner, err := system.Duel(skill(-1.7e308), skill(-1.7e308), rating.Loss)
		if err != nil {
			t.Fatalf("Duel rescued by the floor error: %v", err)
		}

		if loser.Rating != 100 || winner.Rating != 100 {
			t.Errorf("Duel rescued by the floor = %v, %v, want both at the floor of 100", loser.Rating, winner.Rating)
		}
	})

	t.Run("overflow above the floor", func(t *testing.T) {
		t.Parallel()

		system, err := New(K(1e308), Floor(100))
		if err != nil {
			t.Fatalf("New(K(1e308), Floor(100)) error: %v", err)
		}

		// The winner rises past the largest finite rating, where no floor
		// reaches, so the duel still overflows.
		a, b, err := system.Duel(skill(1.7e308), skill(math.MaxFloat64), rating.Win)
		if !errors.Is(err, ErrOverflow) || a != (Skill{}) || b != (Skill{}) {
			t.Errorf("overflowing duel = %v, %v, %v; want two zero skills and an error wrapping ErrOverflow", a, b, err)
		}
	})
}

// TestDuel_Schedule pins the duel whose sides sit in different bands: each
// side moves by the K of its own band, so the update is not zero-sum and the
// test states the sum.
func TestDuel_Schedule(t *testing.T) {
	t.Parallel()

	system, err := New(K(32), Schedule(Band{From: 1600, K: 16}))
	if err != nil {
		t.Fatalf("New(K(32), Schedule(Band{From: 1600, K: 16})) error: %v", err)
	}

	// A 200-point favourite wins 1/(1+10^(-0.5)) = 0.7597469266479596 of the
	// points. The winner sits in the band and moves by K 16:
	// 1700 + 16*(1-0.7597469266479596) = 1703.8440491736327. The underdog
	// keeps the plain K 32: 1500 - 32*(1-0.7597469266479596) =
	// 1492.3119016527346. The sum 3200 loses 3.8440491736327.
	checkDuel(t, system, skill(1700), skill(1500), rating.Win,
		1703.8440491736327, 1492.3119016527346, 3196.1559508263673)
}

// TestRate_ScheduledThreeSides checks a three-sided replay through the
// schedule against the duels played by hand in rank order, where a side whose
// rating crosses the band boundary mid-replay takes its next duel with the
// new K.
func TestRate_ScheduledThreeSides(t *testing.T) {
	t.Parallel()

	system, err := New(K(20), Schedule(Band{From: 1510, K: 10}))
	if err != nil {
		t.Fatalf("New(K(20), Schedule(Band{From: 1510, K: 10})) error: %v", err)
	}

	newcomer := system.Newcomer()

	// Ranks {1, 0, 2} play the pairs (1, 0), (1, 2) and (0, 2) in that order.
	// The first duel lifts side 1 to 1510, so its second duel moves by the
	// band's K 10 while its opponent keeps the plain K 20.
	want := []Skill{newcomer, newcomer, newcomer}
	want[0], want[1] = mustDuel(t, system, want[0], want[1], rating.Loss)
	want[1], want[2] = mustDuel(t, system, want[1], want[2], rating.Win)
	want[0], want[2] = mustDuel(t, system, want[0], want[2], rating.Win)

	got, err := system.Rate([]Skill{newcomer, newcomer, newcomer}, rating.Match{Ranks: []int{1, 0, 2}})
	if err != nil {
		t.Fatalf("Rate of ranks [1 0 2] error: %v", err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("Rate of ranks [1 0 2] = %v, want the duels played by hand %v", got, want)
	}
}
