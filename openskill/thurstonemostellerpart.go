package openskill

// thurstoneMostellerPartial is the Thurstone-Mosteller model of Weng and Lin
// (2011) with partial pairing: each team is compared only with the teams
// ranked within pairingWindow places of it (in ascending rank order), using the
// truncated V and W functions when the two teams share a rank, and the summed
// mean shift and variance shrinkage are divided by the number of those
// comparisons.
type thurstoneMostellerPartial struct{}

// newThurstoneMostellerPartial returns the Thurstone-Mosteller partial-pairing update rule.
func newThurstoneMostellerPartial() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return thurstoneMostellerPartial{}
}

// rate applies one match to squads given in ascending rank order.
func (thurstoneMostellerPartial) rate(cfg *modelConfig, squads []squad) []squad {
	return partialPairing(cfg, squads, tmPairing(2))
}
