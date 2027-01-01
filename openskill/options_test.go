// This file pins the posteriors the two options change: the draw margin Epsilon sets on the two Thurstone-Mosteller models and the window size PairingWindow sets on the two partial pairings, against the pinned openskill.py reference.

package openskill

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// optionCases holds, per option setting, the flattened posterior of six newcomer teams of
// sizes 1,2,1,1,2,1 rated with ranks 3,1,4,0,5,2, from the pinned openskill.py reference
// (commit 65a675d21d9a0d5405731385e83be9aa781537ec) at 17 significant digits, with the
// margin epsilon on both Thurstone-Mosteller models, the window_size on both partial
// models and the kappa floor on the full Bradley-Terry model each moved off its default
// (0.1, 4 and 0.0001). The margin moves only the two
// Thurstone-Mosteller posteriors; a window of 1 leaves the top side one comparison and a
// window of 8, past the six ranks, lets every side see every side while the update still
// averages, so both partial models stay below their full siblings' spread (BT winner
// 28.71 at window 1 and 28.06 at window 8 against 40.32 full; TM 28.05 and 27.49
// against 55.80 full). The kappa row comes from the run that
// python3 /home/lars/.cache/go-rating/refs/run_t184_kappa.py prints: at 0.9 the floor
// binds on every member of the full Bradley-Terry update and holds every posterior sigma
// at one same floored value while every mean keeps the value of the default run.
var optionCases = []struct {
	name     string
	model    Model
	options  []Option
	expected []Skill
}{
	{
		name: "epsilon 0, full pairing", model: ThurstoneMostellerFull, options: []Option{Epsilon(0)},
		expected: []Skill{
			{29.304989841638186, 4.9655933913097128},
			{20.663340496502911, 6.4023167300519948},
			{20.663340496502911, 6.4023167300519948},
			{20.894043488522616, 4.9655933913097128},
			{55.676588377554651, 4.2043548955176355},
			{-14.254898398972117, 3.3725111347150736},
			{-14.254898398972117, 3.3725111347150736},
			{37.715936194753752, 4.9655933913097128},
		},
	},
	{
		name: "epsilon 0.5, full pairing", model: ThurstoneMostellerFull, options: []Option{Epsilon(0.5)},
		expected: []Skill{
			{29.270454576970018, 4.9104866773521847},
			{20.699295548198492, 6.3657696389045686},
			{20.699295548198492, 6.3657696389045686},
			{20.603211668774925, 4.9104866773521847},
			{56.306750120964352, 4.1464126787890425},
			{-14.817409400072904, 3.3411599829573082},
			{-14.817409400072904, 3.3411599829573082},
			{37.937697485165117, 4.9104866773521847},
		},
	},
	{
		name: "epsilon 0, partial pairing", model: ThurstoneMostellerPartial, options: []Option{Epsilon(0)},
		expected: []Skill{
			{25.025781572171969, 8.2639576122309393},
			{25.19392717979952, 8.2773395442482087},
			{25.19392717979952, 8.2773395442482087},
			{24.184686936860412, 8.2639576122309393},
			{27.339213553060297, 8.2550273594792536},
			{22.32169657654542, 8.2556204181262558},
			{22.32169657654542, 8.2556204181262558},
			{25.866876207483525, 8.2639576122309393},
		},
	},
	{
		name: "epsilon 0.5, partial pairing", model: ThurstoneMostellerPartial, options: []Option{Epsilon(0.5)},
		expected: []Skill{
			{25.021867480149474, 8.2635204125012471},
			{25.201156561964535, 8.2769264729510841},
			{25.201156561964535, 8.2769264729510841},
			{24.167998968153967, 8.2635204125012471},
			{27.370103673388293, 8.2545739396424711},
			{22.296447573595508, 8.2553791180806844},
			{22.296447573595508, 8.2553791180806844},
			{25.875735992144982, 8.2635204125012471},
		},
	},
	{
		name: "window 1, Bradley-Terry", model: BradleyTerryPartial, options: []Option{PairingWindow(1)},
		expected: []Skill{
			{25, 8.0659014135436795},
			{23.518812303589073, 8.2072981685697712},
			{23.518812303589073, 8.2072981685697712},
			{25.536551241528294, 8.1557077458398926},
			{28.708491976197081, 8.2445358910068247},
			{21.291508023802919, 8.2072981685697712},
			{21.291508023802919, 8.2072981685697712},
			{25.944636454882637, 8.1557077458398926},
		},
	},
	{
		name: "window 1, Thurstone-Mosteller", model: ThurstoneMostellerPartial, options: []Option{PairingWindow(1)},
		expected: []Skill{
			{25, 8.249324720553215},
			{23.88293773266637, 8.2656297637848066},
			{23.88293773266637, 8.2656297637848066},
			{25.472541293574977, 8.2605440894893114},
			{28.054189634146617, 8.2717482410711263},
			{21.945810365853383, 8.2459297315235087},
			{21.945810365853383, 8.2459297315235087},
			{25.644520973758652, 8.2744543695700763},
		},
	},
	{
		name: "window 8, Bradley-Terry", model: BradleyTerryPartial, options: []Option{PairingWindow(8)},
		expected: []Skill{
			{25.065397179936273, 8.137825765586495},
			{25.098830479146333, 8.2014394501213737},
			{25.098830479146333, 8.2014394501213737},
			{24.011241382680073, 8.137825765586495},
			{28.064630486363132, 8.137825765586495},
			{21.640347494681723, 8.2014394501213737},
			{21.640347494681723, 8.2014394501213737},
			{26.11955297719247, 8.137825765586495},
		},
	},
	{
		name: "window 8, Thurstone-Mosteller", model: ThurstoneMostellerPartial, options: []Option{PairingWindow(8)},
		expected: []Skill{
			{25.025003497534119, 8.2638698668616346},
			{25.195364908734586, 8.2772568006433342},
			{25.195364908734586, 8.2772568006433342},
			{24.181360678735452, 8.2638698668616346},
			{27.487140081856648, 8.2583014350738928},
			{22.242484516806414, 8.2536444215937745},
			{22.242484516806414, 8.2536444215937745},
			{25.868646316332786, 8.2638698668616346},
		},
	},
	{
		name: "kappa 0.9, full pairing", model: BradleyTerryFull, options: []Option{Kappa(0.9)},
		expected: []Skill{
			{25.326985899681361, 7.9060894252468454},
			{25.494152395731657, 7.9060894252468454},
			{25.494152395731657, 7.9060894252468454},
			{20.056206913400363, 7.9060894252468454},
			{40.323152431815657, 7.9060894252468454},
			{8.2017374734086097, 7.9060894252468454},
			{8.2017374734086097, 7.9060894252468454},
			{30.597764885962356, 7.9060894252468454},
		},
	},
}

// TestOptions_Reference pins the optionCases values through RateTeams.
func TestOptions_Reference(t *testing.T) {
	t.Parallel()

	sizes := []int{1, 2, 1, 1, 2, 1}

	for _, tc := range optionCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			system, err := New(tc.model, tc.options...)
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
