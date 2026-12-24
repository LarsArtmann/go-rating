package architecture

// onlineSurface is the oracle of the five online systems: one line per
// exported declaration, in declaration order. A change to that surface fails
// TestPublicSurfaceMatchesOracle until this oracle changes with it.
var onlineSurface = map[string][]string{
	"elo":       {},
	"glicko":    {},
	"glicko2":   {},
	"trueskill": {},
	"openskill": {},
}
