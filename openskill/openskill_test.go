package openskill

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// TestDefault checks that Default is the Plackett-Luce system with reference defaults.
func TestDefault(t *testing.T) {
	t.Parallel()

	system := Default()
	if newcomer := system.Newcomer(); newcomer.Mu != 25 || newcomer.Sigma != 25.0/3 {
		t.Errorf("Newcomer: got %v, want mu 25 sigma 25/3", newcomer)
	}

	if system.model != newPlackettLuce() {
		t.Error("Default: model is not PlackettLuce")
	}
}

// invalidOptionCalls maps a subtest name to the New call whose options must be rejected.
var invalidOptionCalls = map[string]func() error{
	"nan mean": func() error {
		_, err := New(PlackettLuce, Mu(math.NaN()))

		return err
	},
	"zero sigma": func() error {
		_, err := New(PlackettLuce, Sigma(0))

		return err
	},
	"negative sigma": func() error {
		_, err := New(PlackettLuce, Sigma(-1))

		return err
	},
	"infinite sigma": func() error {
		_, err := New(PlackettLuce, Sigma(math.Inf(1)))

		return err
	},
	"zero beta": func() error {
		_, err := New(PlackettLuce, Beta(0))

		return err
	},
	"negative beta": func() error {
		_, err := New(PlackettLuce, Beta(-1))

		return err
	},
	"infinite beta": func() error {
		_, err := New(PlackettLuce, Beta(math.Inf(-1)))

		return err
	},
	"negative tau": func() error {
		_, err := New(PlackettLuce, Tau(-0.1))

		return err
	},
	"negative kappa": func() error {
		_, err := New(PlackettLuce, Kappa(-0.001))

		return err
	},
	"nan kappa": func() error {
		_, err := New(PlackettLuce, Kappa(math.NaN()))

		return err
	},
	"kappa of one": func() error {
		_, err := New(PlackettLuce, Kappa(1))

		return err
	},
	"nan epsilon": func() error {
		_, err := New(ThurstoneMostellerPartial, Epsilon(math.NaN()))

		return err
	},
	"negative epsilon": func() error {
		_, err := New(ThurstoneMostellerPartial, Epsilon(-0.1))

		return err
	},
	"infinite epsilon": func() error {
		_, err := New(ThurstoneMostellerPartial, Epsilon(math.Inf(1)))

		return err
	},
	"zero window": func() error {
		_, err := New(BradleyTerryPartial, PairingWindow(0))

		return err
	},
	"negative window": func() error {
		_, err := New(BradleyTerryPartial, PairingWindow(-1))

		return err
	},
	"epsilon on a model that never reads it": func() error {
		_, err := New(PlackettLuce, Epsilon(0.5))

		return err
	},
	"window on a model that never reads it": func() error {
		_, err := New(ThurstoneMostellerFull, PairingWindow(1))

		return err
	},
}

// TestNew checks that valid options are applied and broken ones rejected.
func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("valid options are applied", func(t *testing.T) {
		t.Parallel()

		system, err := New(PlackettLuce, Mu(10), Sigma(2), Beta(1), Tau(0), Kappa(0.01))
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		if newcomer := system.Newcomer(); newcomer.Mu != 10 || newcomer.Sigma != 2 {
			t.Errorf("Newcomer: got %v, want mu 10 sigma 2", newcomer)
		}
	})

	for name, call := range invalidOptionCalls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := call(); !errors.Is(err, ErrInvalidOption) {
				t.Errorf("New: got %v, want %v", err, ErrInvalidOption)
			}
		})
	}

	t.Run("unknown model", func(t *testing.T) {
		t.Parallel()

		if _, err := New(Model(99)); !errors.Is(err, rating.ErrUnsupported) {
			t.Errorf("New(Model(99)): got %v, want %v", err, rating.ErrUnsupported)
		}
	})
	t.Run("empty team", func(t *testing.T) {
		t.Parallel()

		_, err := Default().RateTeams([][]Skill{{}, {Default().Newcomer()}}, rating.Match{})
		if !errors.Is(err, rating.ErrUnsupported) {
			t.Errorf("RateTeams: got %v, want %v", err, rating.ErrUnsupported)
		}
	})
}

// TestRate_Rejects checks that Rate refuses matches it cannot rate.
func TestRate_Rejects(t *testing.T) {
	t.Parallel()

	skill := Skill{Mu: 25, Sigma: 25.0 / 3}
	for _, tc := range []struct {
		name   string
		skills []Skill
		match  rating.Match
		want   error
	}{
		{"one side", []Skill{skill}, rating.Match{}, rating.ErrTooFewSides},
		{"nan skill", []Skill{{Mu: math.NaN(), Sigma: 25.0 / 3}, skill}, rating.Match{}, rating.ErrInvalidSkill},
		{"zero sigma", []Skill{{Mu: 25}, skill}, rating.Match{}, rating.ErrInvalidSkill},
		{"negative weight", []Skill{skill, skill}, rating.Match{Weights: [][]float64{{-1}, {1}}}, rating.ErrInvalidWeight},
		{"rank count", []Skill{skill, skill}, rating.Match{Ranks: []int{0}}, rating.ErrRankCount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := Default().Rate(tc.skills, tc.match); !errors.Is(err, tc.want) {
				t.Errorf("Rate: got %v, want %v", err, tc.want)
			}
		})
	}
}

// TestRate_ThreeSides checks the winner gains mean while the tied losers lose it.
func TestRate_ThreeSides(t *testing.T) {
	t.Parallel()

	system := Default()

	teams := []Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate: %v", err)
	}

	if len(rated) != 3 {
		t.Fatalf("Rate: got %d skills, want 3", len(rated))
	}

	for i, s := range rated {
		if !mathx.Finite(s.Mu) || !mathx.Finite(s.Sigma) || s.Sigma <= 0 {
			t.Errorf("skill %d: got %v, want finite with positive sigma", i, s)
		}
	}

	if rated[0].Mu <= 25 {
		t.Errorf("winner mean: got %v, want above 25", rated[0].Mu)
	}

	for i, s := range rated[1:] {
		if s.Mu >= 25 {
			t.Errorf("skill %d mean: got %v, want below 25", i+1, s.Mu)
		}
	}
}

// TestModel_String checks the hyphenated name of every model constant.
func TestModel_String(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		model Model
		want  string
	}{
		{PlackettLuce, "plackett-luce"},
		{BradleyTerryFull, "bradley-terry-full"},
		{BradleyTerryPartial, "bradley-terry-partial"},
		{ThurstoneMostellerFull, "thurstone-mosteller-full"},
		{ThurstoneMostellerPartial, "thurstone-mosteller-partial"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()

			if got := tc.model.String(); got != tc.want {
				t.Errorf("String: got %q, want %q", got, tc.want)
			}
		})
	}
}

// failIf wants err to wrap want.
func failIf(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

// noErr wants err to be nil and names the operation in the failure.
func noErr(t *testing.T, err error, op string) {
	t.Helper()

	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
}

// Example rates three newcomers in finishing order and prints their posterior means.
func Example() {
	system := Default()

	teams := []Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 2}})
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	for _, s := range rated {
		fmt.Printf("%.2f\n", s.Mu)
	}
	// Output:
	// 27.87
	// 25.72
	// 21.41
}
