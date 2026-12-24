package architecture

// contractSurface is the oracle of the contract and of the suite: one line per
// exported declaration, in declaration order. A change to that surface fails
// TestPublicSurfaceMatchesOracle until this oracle changes with it.
var contractSurface = map[string][]string{
	"rating":     {},
	"ratingtest": {},
}
