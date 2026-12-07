package openskill

// thurstoneMostellerFull is the Thurstone-Mosteller model of Weng and Lin
// (2011) with full pairing: every team is compared with every other team of
// the match, against each of them once, using the truncated V and W
// functions when the two teams share a rank.
type thurstoneMostellerFull struct{}

// newThurstoneMostellerFull returns the Thurstone-Mosteller full-pairing update rule.
func newThurstoneMostellerFull() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return thurstoneMostellerFull{}
}

// rate applies one match to squads given in ascending rank order.
func (thurstoneMostellerFull) rate(cfg *modelConfig, squads []squad) []squad {
	return fullPairing(cfg, squads, tmPairing(1))
}
