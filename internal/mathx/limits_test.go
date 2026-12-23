package mathx

import (
	"math"
	"testing"
)

// TestNormalCDFInverse_Limits pins the limit behaviour of NormalCDFInverse at
// the ends of the support and in the far lower tail, where the inversion can
// no longer resolve the argument: at or below 2^-55 it answers minus
// infinity, and at 2^-54, the top of the plateau the cut leaves behind, it
// still matches the true quantile, taken from Python's statistics.NormalDist
// as the executed reference, to 1e-6. Measured 2026-12-23.
func TestNormalCDFInverse_Limits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		p    float64
		want float64
		tol  float64
	}{
		{"zero answers minus infinity", 0, math.Inf(-1), 0},
		{"one answers plus infinity", 1, math.Inf(1), 0},
		{"below the cut of 2^-55", 2.75e-17, math.Inf(-1), 0},
		{"top of the plateau at 2^-54", 5.5511e-17, -8.292361399767021, 1e-6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NormalCDFInverse(tt.p)
			if math.IsInf(tt.want, 0) {
				if got != tt.want {
					t.Errorf("NormalCDFInverse(%v) = %v, want %v", tt.p, got, tt.want)
				}

				return
			}

			if math.IsNaN(got) || math.Abs(got-tt.want) > tt.tol {
				t.Errorf("NormalCDFInverse(%v) = %v, want %v within %v", tt.p, got, tt.want, tt.tol)
			}
		})
	}
}
