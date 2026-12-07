package mathx

import "math"

// Named constants of the Elo scale, so the expression below carries no magic
// numbers.
const (
	eloOrigin  = 1500.0    // Elo rating of an ability of zero
	eloSpan    = 400.0     // Elo difference worth a tenfold ratio of worths
	eloBaseLog = math.Ln10 // natural logarithm of the base of the Elo scale
)

// Finite reports whether v is a usable number: neither NaN nor infinite.
func Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Elo converts an ability, the natural logarithm of a worth, to the Elo scale:
// an ability of zero is rated 1500 and ten times the worth is 400 points.
func Elo(ability float64) float64 {
	return eloOrigin + ability*eloSpan/eloBaseLog
}
