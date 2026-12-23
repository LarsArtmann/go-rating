package mathx

import (
	"fmt"
	"math"
	"testing"
)

func TestProbe(t *testing.T) {
	for _, p := range []float64{0, 1e-300, 1e-20, 1e-17, 5e-17, 1e-16, 1e-10, 0.5, 1 - 1e-16, 1} {
		got := NormalCDFInverse(p)
		fmt.Printf("p=%-8v got=%v finite=%v inf1=%v\n", p, got, Finite(got), math.IsInf(got, -1))
	}
}
