package openskill

// thurstoneMostellerPartial is the Thurstone-Mosteller model of Weng and Lin
// (2011) with partial pairing: each team is compared only with the teams
// ranked within the system's pairing window of it (in ascending rank order),
// using the truncated V and W functions, which the draw margin Epsilon sets,
// when the two teams share a rank, and the summed mean shift and variance
// shrinkage are divided by the number of those comparisons.
type thurstoneMostellerPartial struct{}

// newThurstoneMostellerPartial returns the Thurstone-Mosteller partial-pairing update rule.
func newThurstoneMostellerPartial() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return thurstoneMostellerPartial{}
}

// rate applies one match to sides given in ascending rank order.
func (thurstoneMostellerPartial) rate(cfg *modelConfig, sides []side) []side {
	return partialPairing(cfg, sides, tmPairing(2))
}
