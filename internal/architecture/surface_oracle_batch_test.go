package architecture

// batchSurface is the oracle of the four batch models: one line per exported
// declaration, in declaration order. A change to that surface fails
// TestPublicSurfaceMatchesOracle until this oracle changes with it.
var batchSurface = map[string][]string{
	"bradleyterry": {},
	"plackettluce": {},
	"davidson":     {},
	"whr":          {},
}
