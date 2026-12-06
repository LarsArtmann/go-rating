// Package mathx holds the elementary numerical helpers for go-rating. It is
// the single place where the standard normal distribution is computed.
package mathx

import "math"

// Named constants for the standard normal formulas, so the expressions below
// carry no magic numbers.
const (
	// sqrtTwo is the square root of two, the scale of the standard normal.
	sqrtTwo = math.Sqrt2
	// half is the factor 0.5 that turns Erfc into a distribution function.
	half = 0.5
	// two is the factor 2 that scales p and completes 2*pi in the density.
	two = 2.0
)

// NormalPDF returns the standard normal density at x.
func NormalPDF(x float64) float64 {
	return math.Exp(-x*x/two) / math.Sqrt(two*math.Pi)
}

// NormalCDF returns the standard normal distribution function at x. It stays
// accurate in both tails because it is computed from the complementary error
// function, and it underflows to 0 for x below about -38 and to 1 above 38.
func NormalCDF(x float64) float64 {
	return half * math.Erfc(-x/sqrtTwo)
}

// NormalCDFInverse returns the inverse of NormalCDF for p strictly between 0 and 1.
func NormalCDFInverse(p float64) float64 {
	return -sqrtTwo * math.Erfcinv(two*p)
}
