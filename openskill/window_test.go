// This file tests the partial pairing of the Bradley-Terry partial model: which opponents a team is compared with, window by window.

package openskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// windowCases holds, per model, the flattened posterior of six newcomer teams of
// sizes 1,2,1,1,2,1 rated with ranks 3,1,4,0,5,2, from the pinned openskill.py
// reference at 17 significant digits; the published scenarios (four teams at most)
// never reach past the partial-pairing four-rank window. Both partial models differ
// from their full siblings here (BT winner/loser means 27.9037/21.7276 partial vs
// 40.3232/8.2017 full; TM 27.3454/22.3167 vs 55.8022/-14.3672), proving the window active.
var windowCases = []struct {
	model    Model
	expected []Skill
}{
	{PlackettLuce, []Skill{
		{26.026134001773588, 8.2598919478168682},
		{26.070938050286681, 8.2485916733867342},
		{26.070938050286681, 8.2485916733867342},
		{25.284669673348713, 8.2312657005980761},
		{27.412899864319691, 8.3200733036050298},
		{18.597330382283232, 8.106413781694247},
		{18.597330382283232, 8.106413781694247},
		{26.608028027988095, 8.2841067411739893},
	}},
	{BradleyTerryFull, []Skill{
		{25.326985899681361, 7.3017453666682748},
		{25.494152395731657, 7.6493457049920579},
		{25.494152395731657, 7.6493457049920579},
		{20.056206913400363, 7.3017453666682748},
		{40.323152431815657, 7.3017453666682748},
		{8.2017374734086097, 7.6493457049920579},
		{8.2017374734086097, 7.6493457049920579},
		{30.597764885962356, 7.3017453666682748},
	}},
	{BradleyTerryPartial, []Skill{
		{25.065397179936273, 8.137825765586495},
		{25.098830479146333, 8.2014394501213737},
		{25.098830479146333, 8.2014394501213737},
		{24.011241382680073, 8.137825765586495},
		{27.903665113904644, 8.1109288755529949},
		{21.727557362401424, 8.1999741164565165},
		{21.727557362401424, 8.1999741164565165},
		{26.11955297719247, 8.137825765586495},
	}},
	{ThurstoneMostellerFull, []Skill{
		{29.298278927906058, 4.9545584131966933},
		{20.670226214100953, 6.3950534399491401},
		{20.670226214100953, 6.3950534399491401},
		{20.836335879679499, 4.9545584131966933},
		{55.802170487105641, 4.1927365147636557},
		{-14.367233484924768, 3.3662147779122216},
		{-14.367233484924768, 3.3662147779122216},
		{37.760221976132613, 4.9545584131966933},
	}},
	{ThurstoneMostellerPartial, []Skill{
		{25.025003497534119, 8.2638698668616346},
		{25.195364908734586, 8.2772568006433342},
		{25.195364908734586, 8.2772568006433342},
		{24.181360678735452, 8.2638698668616346},
		{27.345377693784155, 8.254936311066464},
		{22.31665305454467, 8.2555719676668495},
		{22.31665305454467, 8.2555719676668495},
		{25.868646316332786, 8.2638698668616346},
	}},
}

// TestPartialPairing_Window pins the windowCases values through RateTeams.
func TestPartialPairing_Window(t *testing.T) {
	t.Parallel()

	sizes := []int{1, 2, 1, 1, 2, 1}

	for _, tc := range windowCases {
		t.Run(tc.model.String(), func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			rated, err := system.RateTeams(newcomers(25, 25.0/3, sizes), rating.Match{Ranks: []int{3, 1, 4, 0, 5, 2}})
			if err != nil {
				t.Fatalf("RateTeams: %v", err)
			}

			within(t, flatten(rated), tc.expected, rateTolerance)
		})
	}
}
