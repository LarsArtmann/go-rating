package mathx

import (
	"math"
	"testing"
)

// Tolerances for the published high-precision reference values below.
const (
	// absTolTight is the absolute tolerance for the density and distribution
	// tables and for the round-trip test.
	absTolTight = 1e-12
	// absTolInverse is the absolute tolerance for the inverse table.
	absTolInverse = 1e-9
	// relTolTail is the relative tolerance for the far-tail distribution value,
	// whose absolute magnitude is too small for an absolute check.
	relTolTail = 1e-9
)

// TestNormalPDF checks the standard normal density against published values.
func TestNormalPDF(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		x    float64
		want float64
	}{
		{"zero", 0, 0.3989422804014327},
		{"one", 1, 0.24197072451914337},
		{"minus one", -1, 0.24197072451914337},
		{"two and a half", 2.5, 0.01752830049356854},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NormalPDF(tt.x)
			if math.Abs(got-tt.want) > absTolTight {
				t.Errorf("NormalPDF(%v) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

// TestNormalCDF checks the standard normal distribution function against
// published values, including the symmetric quantiles and the underflow tails.
func TestNormalCDF(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		x    float64
		want float64
	}{
		{"zero", 0, 0.5},
		{"upper two sigma", 1.959963984540054, 0.975},
		{"lower two sigma", -1.959963984540054, 0.025},
		{"one", 1, 0.8413447460685429},
		{"plus forty underflows", 40, 1},
		{"minus forty underflows", -40, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NormalCDF(tt.x)
			if math.Abs(got-tt.want) > absTolTight {
				t.Errorf("NormalCDF(%v) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

// TestNormalCDFFarTail checks that the far lower tail at -8 keeps its
// published value, comparing relatively since the value itself is tiny.
func TestNormalCDFFarTail(t *testing.T) {
	t.Parallel()

	const (
		tailPoint = -8
		want      = 6.220960574271786e-16
	)

	got := NormalCDF(tailPoint)
	if math.Abs(got-want)/math.Abs(want) > relTolTail {
		t.Errorf("NormalCDF(%v) = %v, want %v (relative)", tailPoint, got, want)
	}
}

// TestNormalCDFInverse checks the quantile function against published values.
func TestNormalCDFInverse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		p    float64
		want float64
	}{
		{"median", 0.5, 0},
		{"just above median", 0.55, 0.1256613468550741},
		{"upper two sigma", 0.975, 1.959963984540054},
		{"lower two sigma", 0.025, -1.959963984540054},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NormalCDFInverse(tt.p)
			if math.Abs(got-tt.want) > absTolInverse {
				t.Errorf("NormalCDFInverse(%v) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}
}

// TestNormalCDFInverseRoundTrip checks that applying the distribution to the
// quantile returns the original probability within the tight tolerance.
func TestNormalCDFInverseRoundTrip(t *testing.T) {
	t.Parallel()

	for _, p := range []float64{0.001, 0.1, 0.3, 0.5, 0.7, 0.9, 0.999} {
		got := NormalCDF(NormalCDFInverse(p))
		if math.Abs(got-p) > absTolTight {
			t.Errorf("NormalCDF(NormalCDFInverse(%v)) = %v, want %v", p, got, p)
		}
	}
}

// TestFinite checks that only NaN and the infinities are rejected.
func TestFinite(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		v    float64
		want bool
	}{
		{"zero", 0, true},
		{"negative", -1.5, true},
		{"largest", math.MaxFloat64, true},
		{"not a number", math.NaN(), false},
		{"plus infinite", math.Inf(1), false},
		{"minus infinite", math.Inf(-1), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Finite(tt.v); got != tt.want {
				t.Errorf("Finite(%v) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

// TestElo checks the Elo scale of an ability against the ratings the scale is
// defined by: zero ability is 1500 and ln 10 is 400 points above it.
func TestElo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ability float64
		want    float64
	}{
		{"zero", 0, 1500},
		{"ten times the worth", math.Ln10, 1900},
		{"a tenth of the worth", -math.Ln10, 1100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Elo(tt.ability); math.Abs(got-tt.want) > absTolTight {
				t.Errorf("Elo(%v) = %v, want %v", tt.ability, got, tt.want)
			}
		})
	}
}
