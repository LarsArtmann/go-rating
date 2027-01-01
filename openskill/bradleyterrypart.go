package openskill

// bradleyTerryPartial is the Bradley-Terry model of Weng and Lin (2011) with
// partial pairing: each team is compared only with the teams ranked within
// the system's pairing window of it (in ascending rank order), and the summed
// mean shift and variance shrinkage are divided by the number of those
// comparisons.
type bradleyTerryPartial struct{}

// newBradleyTerryPartial returns the Bradley-Terry partial-pairing update rule.
func newBradleyTerryPartial() rater { //nolint:ireturn // the constructor deliberately hands the model's strategy to the rating system as the rater interface
	return bradleyTerryPartial{}
}

// rate applies one match to sides given in ascending rank order.
func (bradleyTerryPartial) rate(cfg *modelConfig, sides []side) []side {
	return partialPairing(cfg, sides, btPairSum)
}
