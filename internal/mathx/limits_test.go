package mathx

import (
	"math"
	"testing"
)

// TestNormalCDFInverse_Limits pins the limit behaviour of NormalCDFInverse at
// the ends of the support and at the smallest probability the inversion
// resolves, measured 2026-12-23.
func TestNormalCDFInverse_Limits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		p    float64
		want float64
	}{
		{"zero answers minus infinity", 0, math.Inf(-1)},
		{"one answers plus infinity", 1, math.Inf(1)},
		{"at the measured bound", 1e-17, math.Inf(-1)},
		{"just above the measured bound", 5e-17, -8.292361075813595},
		{"median", 0.5, 0},
		{"upper two sigma", 0.975, 1.959963984540054},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NormalCDFInverse(tt.p)
			if math.IsInf(tt.want, 0) && got != tt.want {
				t.Errorf("NormalCDFInverse(%v) = %v, want %v", tt.p, got, tt.want)
			}

			if !math.IsInf(tt.want, 0) && math.Abs(got-tt.want) > absTolInverse {
				t.Errorf("NormalCDFInverse(%v) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}
}
