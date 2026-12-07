package openskill

// bradleyTerryFull is the Bradley-Terry model of Weng and Lin (2011) with
// full pairing: every team is compared with every other team of the match.
type bradleyTerryFull struct{}

// newBradleyTerryFull returns the Bradley-Terry full-pairing update rule.
func newBradleyTerryFull() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return bradleyTerryFull{}
}

// rate applies one match to squads given in ascending rank order.
func (bradleyTerryFull) rate(cfg *modelConfig, squads []squad) []squad {
	return fullPairing(cfg, squads, btPairSum)
}
