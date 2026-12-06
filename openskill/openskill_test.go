package openskill

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestDefault checks that Default is the Plackett-Luce system with reference defaults.
func TestDefault(t *testing.T) {
	o := Default()
	if n := o.Newcomer(); n.Mu != 25 || n.Sigma != 25.0/3 {
		t.Errorf("Newcomer: got %v, want mu 25 sigma 25/3", n)
	}

	if o.model != newPlackettLuce() {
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
}

// TestNew checks that valid options are applied and broken ones rejected.
func TestNew(t *testing.T) {
	t.Run("valid options are applied", func(t *testing.T) {
		o, err := New(PlackettLuce, Mu(10), Sigma(2), Beta(1), Tau(0), Kappa(0.01))
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		if n := o.Newcomer(); n.Mu != 10 || n.Sigma != 2 {
			t.Errorf("Newcomer: got %v, want mu 10 sigma 2", n)
		}
	})

	for name, call := range invalidOptionCalls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, ErrInvalidOption) {
				t.Errorf("New: got %v, want %v", err, ErrInvalidOption)
			}
		})
	}

	t.Run("unknown model", func(t *testing.T) {
		if _, err := New(Model(99)); !errors.Is(err, rating.ErrUnsupported) {
			t.Errorf("New(Model(99)): got %v, want %v", err, rating.ErrUnsupported)
		}
	})
	t.Run("empty team", func(t *testing.T) {
		_, err := Default().RateTeams([][]Skill{{}, {Default().Newcomer()}}, rating.Match{})
		if !errors.Is(err, rating.ErrUnsupported) {
			t.Errorf("RateTeams: got %v, want %v", err, rating.ErrUnsupported)
		}
	})
}

// TestRate_Rejects checks that Rate refuses matches it cannot rate.
func TestRate_Rejects(t *testing.T) {
	skill := Skill{Mu: 25, Sigma: 25.0 / 3}
	for _, tc := range []struct {
		name   string
		skills []Skill
		match  rating.Match
		want   error
	}{
		{"one side", []Skill{skill}, rating.Match{}, rating.ErrTooFewSides},
		{"nan skill", []Skill{{Mu: math.NaN(), Sigma: 25.0 / 3}, skill}, rating.Match{}, rating.ErrNonFiniteSkill},
		{"zero sigma", []Skill{{Mu: 25}, skill}, rating.Match{}, ErrInvalidOption},
		{"negative weight", []Skill{skill, skill}, rating.Match{Weights: [][]float64{{-1}, {1}}}, rating.ErrInvalidWeight},
		{"rank count", []Skill{skill, skill}, rating.Match{Ranks: []int{0}}, rating.ErrRankCount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Default().Rate(tc.skills, tc.match); !errors.Is(err, tc.want) {
				t.Errorf("Rate: got %v, want %v", err, tc.want)
			}
		})
	}
}

// TestRate_ThreeSides checks the winner gains mean while the tied losers lose it.
func TestRate_ThreeSides(t *testing.T) {
	o := Default()

	rated, err := o.Rate([]Skill{o.Newcomer(), o.Newcomer(), o.Newcomer()}, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		t.Fatalf("Rate: %v", err)
	}

	if len(rated) != 3 {
		t.Fatalf("Rate: got %d skills, want 3", len(rated))
	}

	for i, s := range rated {
		if math.IsNaN(s.Mu) || math.IsNaN(s.Sigma) || s.Sigma <= 0 {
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

// TestPredict_Rejects checks refused predictions and equal-newcomer probabilities.
func TestPredict_Rejects(t *testing.T) {
	o := Default()
	n := o.Newcomer()

	t.Run("one team", func(t *testing.T) {
		_, err := o.PredictWin([][]Skill{{n}})
		failIf(t, err, rating.ErrTooFewSides)
		_, err = o.PredictDraw([][]Skill{{n}})
		failIf(t, err, rating.ErrTooFewSides)
	})
	t.Run("expected score one side", func(t *testing.T) {
		_, err := o.ExpectedScore([]Skill{n})
		failIf(t, err, rating.ErrTooFewSides)
	})
	t.Run("two equal newcomers", func(t *testing.T) {
		wins, err := o.PredictWin([][]Skill{{n}, {n}})
		noErr(t, err, "PredictWin")
		withinFloats(t, wins, []float64{0.5, 0.5}, predictTolerance)

		scores, err := o.ExpectedScore([]Skill{n, n})
		noErr(t, err, "ExpectedScore")
		withinFloats(t, scores, []float64{0.5, 0.5}, predictTolerance)
	})
	t.Run("three equal newcomers", func(t *testing.T) {
		scores, err := o.ExpectedScore([]Skill{n, n, n})
		noErr(t, err, "ExpectedScore")

		if sum := scores[0] + scores[1] + scores[2]; math.Abs(sum-1) > predictTolerance {
			t.Errorf("ExpectedScore: sum %v, want 1", sum)
		}
	})
}

// TestOrdinal checks that a newcomer's ordinal of 25 minus three times 25/3 is zero.
func TestOrdinal(t *testing.T) {
	if got := Default().Ordinal(Default().Newcomer()); got != 0 {
		t.Errorf("Ordinal: got %v, want 0", got)
	}
}

// windowCases holds, per model, the flattened posterior of six newcomer teams of
// sizes 1,2,1,1,2,1 rated with ranks 3,1,4,0,5,2, from the pinned openskill.py
// reference at 17 significant digits; the published scenarios (four teams at most)
// never reach past the partial-pairing four-rank window. Both partial models differ
// from their full siblings here (BT winner/loser means 27.9037/21.7276 partial vs
// 40.3232/8.2017 full; TM 27.3454/22.3167 vs 55.8022/-14.3672), proving the window active.
var windowCases = []struct {
	model    Model
	expected []Skill
}{
	{PlackettLuce, []Skill{
		{26.026134001773588, 8.2598919478168682},
		{26.070938050286681, 8.2485916733867342},
		{26.070938050286681, 8.2485916733867342},
		{25.284669673348713, 8.2312657005980761},
		{27.412899864319691, 8.3200733036050298},
		{18.597330382283232, 8.106413781694247},
		{18.597330382283232, 8.106413781694247},
		{26.608028027988095, 8.2841067411739893},
	}},
	{BradleyTerryFull, []Skill{
		{25.326985899681361, 7.3017453666682748},
		{25.494152395731657, 7.6493457049920579},
		{25.494152395731657, 7.6493457049920579},
		{20.056206913400363, 7.3017453666682748},
		{40.323152431815657, 7.3017453666682748},
		{8.2017374734086097, 7.6493457049920579},
		{8.2017374734086097, 7.6493457049920579},
		{30.597764885962356, 7.3017453666682748},
	}},
	{BradleyTerryPartial, []Skill{
		{25.065397179936273, 8.137825765586495},
		{25.098830479146333, 8.2014394501213737},
		{25.098830479146333, 8.2014394501213737},
		{24.011241382680073, 8.137825765586495},
		{27.903665113904644, 8.1109288755529949},
		{21.727557362401424, 8.1999741164565165},
		{21.727557362401424, 8.1999741164565165},
		{26.11955297719247, 8.137825765586495},
	}},
	{ThurstoneMostellerFull, []Skill{
		{29.298278927906058, 4.9545584131966933},
		{20.670226214100953, 6.3950534399491401},
		{20.670226214100953, 6.3950534399491401},
		{20.836335879679499, 4.9545584131966933},
		{55.802170487105641, 4.1927365147636557},
		{-14.367233484924768, 3.3662147779122216},
		{-14.367233484924768, 3.3662147779122216},
		{37.760221976132613, 4.9545584131966933},
	}},
	{ThurstoneMostellerPartial, []Skill{
		{25.025003497534119, 8.2638698668616346},
		{25.195364908734586, 8.2772568006433342},
		{25.195364908734586, 8.2772568006433342},
		{24.181360678735452, 8.2638698668616346},
		{27.345377693784155, 8.254936311066464},
		{22.31665305454467, 8.2555719676668495},
		{22.31665305454467, 8.2555719676668495},
		{25.868646316332786, 8.2638698668616346},
	}},
}

// TestPartialPairing_Window pins the windowCases values through RateTeams.
func TestPartialPairing_Window(t *testing.T) {
	sizes := []int{1, 2, 1, 1, 2, 1}

	for _, tc := range windowCases {
		t.Run(tc.model.String(), func(t *testing.T) {
			o, err := New(tc.model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			rated, err := o.RateTeams(newcomers(25, 25.0/3, sizes), rating.Match{Ranks: []int{3, 1, 4, 0, 5, 2}})
			if err != nil {
				t.Fatalf("RateTeams: %v", err)
			}

			within(t, flatten(rated), tc.expected, rateTolerance)
		})
	}
}

// fuzzSeeds are the starting pairs of FuzzRate.
var fuzzSeeds = [][2]Skill{
	{{Mu: 25, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: math.NaN(), Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: math.Inf(1), Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: 25, Sigma: 0}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: 25, Sigma: -1}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: 25, Sigma: math.NaN()}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: -1e300, Sigma: 25.0 / 3}, {Mu: 25, Sigma: 25.0 / 3}},
	{{Mu: 1e300, Sigma: 0}, {Mu: 25, Sigma: 25.0 / 3}},
}

// FuzzRate checks that Rate on two skills either reports an error or returns
// two skills with a finite mean and a positive finite sigma, and never panics.
func FuzzRate(f *testing.F) {
	for _, pair := range fuzzSeeds {
		f.Add(pair[0].Mu, pair[0].Sigma, pair[1].Mu, pair[1].Sigma)
	}

	o := Default()

	f.Fuzz(func(t *testing.T, aMu, aSigma, bMu, bSigma float64) {
		a, b := Skill{Mu: aMu, Sigma: aSigma}, Skill{Mu: bMu, Sigma: bSigma}

		rated, err := o.Rate([]Skill{a, b}, rating.Match{})
		if err != nil {
			return
		}

		if len(rated) != 2 {
			t.Fatalf("Rate: got %d skills, want 2", len(rated))
		}

		for i, s := range rated {
			if math.IsNaN(s.Mu) || math.IsInf(s.Mu, 0) || math.IsNaN(s.Sigma) || math.IsInf(s.Sigma, 0) ||
				s.Sigma <= 0 {
				t.Errorf("Rate(%v, %v): skill %d is %v, want finite mean and positive finite sigma", a, b, i, s)
			}
		}
	})
}

// Example rates three newcomers in finishing order and prints their posterior means.
func Example() {
	o := Default()

	rated, err := o.Rate([]Skill{o.Newcomer(), o.Newcomer(), o.Newcomer()}, rating.Match{Ranks: []int{0, 1, 2}})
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
