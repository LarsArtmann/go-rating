package elo

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// tolerance is the absolute error every numeric expectation in this file allows.
const tolerance = 1e-9

// near reports whether got is within tolerance of want.
func near(got, want float64) bool {
	return math.Abs(got-want) <= tolerance
}

// skill builds the Elo skill of one rating value.
func skill(value float64) Skill {
	return Skill{Rating: value}
}

// skillsOf builds one Elo skill per rating value.
func skillsOf(ratings []float64) []Skill {
	skills := make([]Skill, len(ratings))
	for i, value := range ratings {
		skills[i] = skill(value)
	}

	return skills
}

func TestDefault(t *testing.T) {
	t.Parallel()

	system := Default()
	if got := system.Newcomer().Rating; got != 1500 {
		t.Errorf("Default().Newcomer() = %v, want 1500", got)
	}

	winner, loser, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Win)
	if err != nil {
		t.Fatalf("Default() duel of two newcomers error: %v", err)
	}

	if !near(winner.Rating, 1516) || !near(loser.Rating, 1484) {
		t.Errorf("classic update = %v, %v, want 1516, 1484", winner.Rating, loser.Rating)
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		option Option
	}{
		{"zero K", K(0)},
		{"negative K", K(-1)},
		{"NaN K", K(math.NaN())},
		{"infinite initial rating", Initial(math.Inf(1))},
		{"NaN home advantage", HomeAdvantage(math.NaN())},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if _, err := New(test.option); !errors.Is(err, ErrInvalidOption) {
				t.Errorf("New(%s) error = %v, want ErrInvalidOption", test.name, err)
			}
		})
	}

	t.Run("valid options", func(t *testing.T) {
		t.Parallel()

		system, err := New(K(16), Initial(1000))
		if err != nil {
			t.Fatalf("New(K(16), Initial(1000)) error: %v", err)
		}

		if got := system.Newcomer().Rating; got != 1000 {
			t.Errorf("Initial(1000) newcomer = %v, want 1000", got)
		}
	})
}

func TestDuel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		a, b    float64
		outcome rating.Outcome
		wantA   float64
		wantB   float64
	}{
		{"equal newcomers win", 1500, 1500, rating.Win, 1516, 1484},
		{"equal newcomers draw", 1500, 1500, rating.Draw, 1500, 1500},
		{"1600 beats 1400", 1600, 1400, rating.Win, 1607.6880983472654, 1392.3119016527346},
		{"1600 loses to 1400", 1600, 1400, rating.Loss, 1575.6880983472654, 1424.3119016527346},
		{"1600 draws 1400", 1600, 1400, rating.Draw, 1591.6880983472654, 1408.3119016527346},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkDuel(t, Default(), skill(test.a), skill(test.b), test.outcome, test.wantA, test.wantB, test.a+test.b)
		})
	}

	t.Run("home advantage", func(t *testing.T) {
		t.Parallel()

		system, err := New(HomeAdvantage(50))
		if err != nil {
			t.Fatalf("New(HomeAdvantage(50)) error: %v", err)
		}

		checkDuel(t, system, skill(1500), skill(1500), rating.Win, 1513.7131802429317, 1486.2868197570683, 3000)
	})
}

// checkDuel plays one duel and asserts both posterior ratings and that the
// rating sum stays at wantSum: the Elo update is zero-sum.
func checkDuel(t *testing.T, system *Elo, a, b Skill, outcome rating.Outcome, wantA, wantB, wantSum float64) {
	t.Helper()

	gotA, gotB, err := system.Duel(a, b, outcome)
	if err != nil {
		t.Fatalf("Duel(%v, %v, %v) error: %v", a.Rating, b.Rating, outcome, err)
	}

	if !near(gotA.Rating, wantA) || !near(gotB.Rating, wantB) {
		t.Errorf(
			"Duel(%v, %v, %v) = %v, %v, want %v, %v",
			a.Rating,
			b.Rating,
			outcome,
			gotA.Rating,
			gotB.Rating,
			wantA,
			wantB,
		)
	}

	if !near(gotA.Rating+gotB.Rating, wantSum) {
		t.Errorf(
			"update is not zero-sum: %v + %v = %v, want %v",
			gotA.Rating,
			gotB.Rating,
			gotA.Rating+gotB.Rating,
			wantSum,
		)
	}
}

func TestDuel_Rejects(t *testing.T) {
	t.Parallel()

	system := Default()

	t.Run("NaN rating", func(t *testing.T) {
		t.Parallel()

		_, _, err := system.Duel(Skill{Rating: math.NaN()}, system.Newcomer(), rating.Win)
		if !errors.Is(err, rating.ErrInvalidSkill) {
			t.Errorf("duel with NaN rating error = %v, want ErrInvalidSkill", err)
		}
	})
	t.Run("outcome 7", func(t *testing.T) {
		t.Parallel()

		_, _, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Outcome(7))
		if !errors.Is(err, rating.ErrUnsupported) {
			t.Errorf("duel with outcome 7 error = %v, want ErrUnsupported", err)
		}
	})
}

// TestDuel_Overflow checks that an update whose posterior rating is not
// finite returns two zero skills and an error wrapping ErrOverflow, and that
// an update that stays finite with the same K factor is returned unchanged.
func TestDuel_Overflow(t *testing.T) {
	t.Parallel()

	system, err := New(K(1e308))
	if err != nil {
		t.Fatalf("New(K(1e308)) error: %v", err)
	}

	a, b, err := system.Duel(skill(1.7e308), skill(math.MaxFloat64), rating.Win)
	if !errors.Is(err, ErrOverflow) || a != (Skill{}) || b != (Skill{}) {
		t.Errorf("overflowing duel = %v, %v, %v; want two zero skills and an error wrapping ErrOverflow", a, b, err)
	}

	a, b, err = system.Duel(skill(1500), skill(1500), rating.Win)
	if err != nil || a.Rating != 5e307 || b.Rating != -5e307 {
		t.Errorf("win of two newcomers = %v, %v, %v; want 5e+307, -5e+307 and no error", a, b, err)
	}
}

func TestRate(t *testing.T) {
	t.Parallel()

	system := Default()
	newcomer := system.Newcomer()

	got, err := system.Rate([]Skill{newcomer, newcomer, newcomer}, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate of ranks [0 1 1] error: %v", err)
	}

	want := []float64{1531.263693206478, 1484.0339081301693, 1484.7023986633528}
	for side, w := range want {
		if !near(got[side].Rating, w) {
			t.Errorf("side %d = %v, want %v", side, got[side].Rating, w)
		}
	}
}

func TestExpectedScore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ratings []float64
		want    []float64
	}{
		{"two equal skills", []float64{1500, 1500}, []float64{0.5, 0.5}},
		{"1600 and 1400", []float64{1600, 1400}, []float64{0.759746927, 0.240253073}},
		{"three equal skills", []float64{1500, 1500, 1500}, []float64{0.5, 0.5, 0.5}},
		{"1500, 1600 and 1400", []float64{1500, 1600, 1400}, []float64{0.5, 0.6999059632254214, 0.3000940367745785}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkExpectedScores(t, test.ratings, test.want)
		})
	}

	t.Run("one side", func(t *testing.T) {
		t.Parallel()

		_, err := Default().ExpectedScore(skillsOf([]float64{1500}))
		if !errors.Is(err, rating.ErrTooFewSides) {
			t.Errorf("expected score of one side error = %v, want ErrTooFewSides", err)
		}
	})
}

// checkExpectedScores asserts each side's expected score and that all values
// sum to half the number of sides: each of the round robin's games splits one
// point, and the values are averages over those games.
func checkExpectedScores(t *testing.T, ratings, want []float64) {
	t.Helper()

	got, err := Default().ExpectedScore(skillsOf(ratings))
	if err != nil {
		t.Fatalf("ExpectedScore(%v) error: %v", ratings, err)
	}

	sum := 0.0

	for i, w := range want {
		if !near(got[i], w) {
			t.Errorf("side %d expected score = %v, want %v", i, got[i], w)
		}

		sum += got[i]
	}

	if !near(sum, float64(len(want))/2) {
		t.Errorf("expected scores sum to %v, want half the %d sides", sum, len(want))
	}
}

func Example() {
	system := Default()

	winner, loser, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Win)
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Printf("%.2f %.2f\n", winner.Rating, loser.Rating)
	// Output: 1516.00 1484.00
}
