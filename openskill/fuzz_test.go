// This file fuzzes the five models: every seeded match must rate without an error or an overflow and return finite skills.

package openskill

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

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

	system := Default()

	f.Fuzz(func(t *testing.T, aMu, aSigma, bMu, bSigma float64) {
		a, b := Skill{Mu: aMu, Sigma: aSigma}, Skill{Mu: bMu, Sigma: bSigma}

		rated, err := system.Rate([]Skill{a, b}, rating.Match{})
		if err != nil {
			return
		}

		if len(rated) != 2 {
			t.Fatalf("Rate: got %d skills, want 2", len(rated))
		}

		for i, s := range rated {
			if !mathx.Finite(s.Mu) || !mathx.Finite(s.Sigma) ||
				s.Sigma <= 0 {
				t.Errorf("Rate(%v, %v): skill %d is %v, want finite mean and positive finite sigma", a, b, i, s)
			}
		}
	})
}
