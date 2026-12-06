// This file holds the reference vectors of Whole-History Rating: the ratings, deviations and log-likelihoods that the author's implementation produces for a history of four players over fourteen days.

package whr

import (
	"math"
	"testing"
)

// Tolerances against the reference vectors, which the reference computed in
// float32 and with another iteration order over the players.
const (
	eloTolerance     = 0.01 // ratings and deviations, in Elo
	logLikTolerance  = 1e-6
	probabilityTol   = 1e-6
	vectorLinkStones = 100.0 // the link strength of vector B
)

// vectorBDrift is w squared for a link strength of 100: the variance the
// natural rating gains per day, 2·(400/ln 10)² divided by the link strength.
const vectorBDrift = 2 * (400 / math.Ln10) * (400 / math.Ln10) / vectorLinkStones

// The competitor keys are the player numbers the reference assigns by first
// appearance in history_even.txt.
const (
	alice = 0
	bob   = 1
	dave  = 2
	carol = 3
)

// recordedGame is one line of history_even.txt: day, winner, loser. Black and
// white are left out because every game is even.
type recordedGame struct {
	day           int
	winner, loser int
}

// evenHistory is the history of vectors A and B: four players, fourteen even
// games on days 1, 2, 3, 5, 8, 10 and 14.
var evenHistory = [...]recordedGame{
	{1, alice, bob},
	{1, carol, dave},
	{2, bob, carol},
	{2, alice, dave},
	{3, alice, carol},
	{3, bob, dave},
	{5, dave, bob},
	{5, carol, alice},
	{8, dave, carol},
	{8, alice, bob},
	{10, dave, alice},
	{10, carol, bob},
	{14, dave, alice},
	{14, bob, carol},
}

// playerDay is one player-day with the rating and deviation (in Elo) that
// the reference prints on its R and S lines.
type playerDay struct {
	player, day       int
	rating, deviation float64
}

// expectedPrediction is one P line: the reference's probability that the
// black player beats the white player.
type expectedPrediction struct {
	black, white int
	probability  float64
}

// referenceVector is one vector file: its settings and expected values.
type referenceVector struct {
	name          string
	drift         float64
	logLikelihood float64
	days          [28]playerDay
	predictions   [2]expectedPrediction
}

// The expected values come from the author's C++ implementation
// (Remi-Coulom/WHR at commit 93303becb60770bb909cafb76349510f0ed670bf,
// src/CWHR.cpp, run by the driver whr_ref.cpp), executed on history_even.txt
// with the advantage factors fixed at 1 and 200 iterations. Each row is one
// R line joined with the S line of the same player-day.
//
//nolint:dupl // two vector files over the same player-days are alike by nature; the numbers are the data
var referenceVectors = [...]referenceVector{
	{
		name:          "A_default",
		drift:         DefaultDrift,
		logLikelihood: 0.278453662631364,
		days: [...]playerDay{
			{0, 1, 40.7130742722417, 59.3628413373045},   // Alice 1
			{0, 2, 40.5987873570395, 59.0286487059536},   // Alice 2
			{0, 3, 40.3121824078132, 58.837290266423},    // Alice 3
			{0, 5, 39.4680334958449, 58.7325873334645},   // Alice 5
			{0, 8, 38.8405776568847, 58.9780962942106},   // Alice 8
			{0, 10, 38.1517203831391, 59.411620726962},   // Alice 10
			{0, 14, 37.4642434836752, 60.8212604973341},  // Alice 14
			{1, 1, -39.0783872558043, 59.3593623252827},  // Bob 1
			{1, 2, -38.9633742159791, 59.0249081071605},  // Bob 2
			{1, 3, -39.0220054082123, 58.8337209413014},  // Bob 3
			{1, 5, -39.5631386462516, 58.7291705264749},  // Bob 5
			{1, 8, -39.9688138924139, 58.9748404933751},  // Bob 8
			{1, 10, -39.9689963553694, 59.4083508379164}, // Bob 10
			{1, 14, -39.2770557359207, 60.8181292462349}, // Bob 14
			{2, 1, 37.1874124903492, 59.3553944497303},   // Dave 1
			{2, 2, 37.416916806464, 59.0212072713068},    // Dave 2
			{2, 3, 37.8182251574578, 58.8300615850208},   // Dave 3
			{2, 5, 39.0405370529494, 58.7257630924096},   // Dave 5
			{2, 8, 40.4693330918802, 58.9717865870729},   // Dave 8
			{2, 10, 41.1554682767386, 59.4054933222366},  // Dave 10
			{2, 14, 41.8402387397002, 60.815374942874},   // Dave 14
			{3, 1, -38.8311767443886, 59.3584513472411},  // Carol 1
			{3, 2, -39.0617910199147, 59.0243233791027},  // Carol 2
			{3, 3, -39.1186008051828, 58.8331763517804},  // Carol 3
			{3, 5, -38.9629077341193, 58.728693880457},   // Carol 5
			{3, 8, -39.3665716426665, 58.974525959769},   // Carol 8
			{3, 10, -39.3663898113663, 59.4080821237538}, // Carol 10
			{3, 14, -40.0610733625968, 60.8178741549234}, // Carol 14
		},
		predictions: [...]expectedPrediction{
			{dave, alice, 0.50629723072052},
			{alice, dave, 0.493702739477158},
		},
	},
	{
		name:          "B_link100",
		drift:         vectorBDrift,
		logLikelihood: 0.522528173070896,
		days: [...]playerDay{
			{0, 1, 53.0019025482275, 68.1787432065592},   // Alice 1
			{0, 2, 51.9687899705155, 65.6186015642385},   // Alice 2
			{0, 3, 49.3259522059155, 64.3776941335051},   // Alice 3
			{0, 5, 41.2836123396884, 64.0582899257533},   // Alice 5
			{0, 8, 35.7740176279965, 65.8072201558424},   // Alice 8
			{0, 10, 29.3792455073488, 68.6438900459951},  // Alice 10
			{0, 14, 23.1110025819491, 78.0468835925937},  // Alice 14
			{1, 1, -37.844331360756, 68.1277560064998},   // Bob 1
			{1, 2, -36.7432865499198, 65.5662922021711},  // Bob 2
			{1, 3, -37.3700723269862, 64.3241519491733},  // Bob 3
			{1, 5, -42.8136916522927, 64.0154715333449},  // Bob 5
			{1, 8, -46.8771485437469, 65.7693216023773},  // Bob 8
			{1, 10, -46.8915788963731, 68.6045890746457}, // Bob 10
			{1, 14, -40.2229880491175, 78.0037422145237}, // Bob 14
			{2, 1, 20.9133434741541, 68.0846535339525},   // Dave 1
			{2, 2, 23.0237795866728, 65.5348865435578},   // Dave 2
			{2, 3, 26.7006794980593, 64.3009938365453},   // Dave 3
			{2, 5, 37.8736190443816, 64.0066409579647},   // Dave 5
			{2, 8, 50.6775511730524, 65.7805338372447},   // Dave 8
			{2, 10, 56.8452711224272, 68.6225567127203},  // Dave 10
			{2, 14, 62.8951564536571, 78.0313743464452},  // Dave 14
			{3, 1, -35.9245924454247, 68.1032765150728},  // Carol 1
			{3, 2, -38.1364707998727, 65.5530196933825},  // Carol 2
			{3, 3, -38.6047345714209, 64.321666627289},   // Carol 3
			{3, 5, -36.9346901882837, 64.0160545754027},  // Carol 5
			{3, 8, -40.8261817005874, 65.7776523386276},  // Carol 8
			{3, 10, -40.811748806847, 68.6112485363986},  // Carol 10
			{3, 14, -47.7466113191413, 78.0085730678344}, // Carol 14
		},
		predictions: [...]expectedPrediction{
			{dave, alice, 0.557005107402802},
			{alice, dave, 0.442994892597198},
		},
	},
}

// fitEvenHistory rates the even history with the given drift and the
// reference's 200 iterations.
func fitEvenHistory(t *testing.T, drift float64) *Ratings[int] {
	t.Helper()

	data := NewDataset[int]()
	for _, game := range evenHistory {
		if err := data.AddGame(game.day, game.winner, game.loser); err != nil {
			t.Fatalf("AddGame(%d, %d, %d): %v", game.day, game.winner, game.loser, err)
		}
	}

	fitted, err := Fit(data, Drift(drift), Iterations(DefaultIterations))
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}

	return fitted
}

// TestFit_Reference compares the fitted ratings, deviations and relative
// log-likelihood with every R and S line of the vector files.
func TestFit_Reference(t *testing.T) {
	t.Parallel()

	for _, vector := range referenceVectors {
		t.Run(vector.name, func(t *testing.T) {
			t.Parallel()

			fitted := fitEvenHistory(t, vector.drift)

			worstRating, worstDeviation := 0.0, 0.0

			for _, expected := range vector.days {
				got, played := fitted.On(expected.player, expected.day)
				if !played {
					t.Fatalf("On(%d, %d): player did not play that day", expected.player, expected.day)
				}

				ratingGap := math.Abs(got.Rating - expected.rating)
				deviationGap := math.Abs(got.Deviation - expected.deviation)
				worstRating = math.Max(worstRating, ratingGap)
				worstDeviation = math.Max(worstDeviation, deviationGap)

				if ratingGap > eloTolerance {
					t.Errorf("On(%d, %d).Rating = %.6f, want %.6f (off by %.6f)",
						expected.player, expected.day, got.Rating, expected.rating, ratingGap)
				}

				if deviationGap > eloTolerance {
					t.Errorf("On(%d, %d).Deviation = %.6f, want %.6f (off by %.6f)",
						expected.player, expected.day, got.Deviation, expected.deviation, deviationGap)
				}
			}

			logLikelihoodGap := math.Abs(fitted.LogLikelihood() - vector.logLikelihood)
			if logLikelihoodGap > logLikTolerance {
				t.Errorf("LogLikelihood = %.12f, want %.12f (off by %g)",
					fitted.LogLikelihood(), vector.logLikelihood, logLikelihoodGap)
			}

			t.Logf("largest deviations: rating %.6f Elo, deviation %.6f Elo, log-likelihood %.3g",
				worstRating, worstDeviation, logLikelihoodGap)
		})
	}
}

// TestWinProbability_Reference compares the two P lines of each vector. The
// reference's Predict returns a competitor's last played node whenever the
// requested day is not after it, so its prediction for day 10 of this history
// does not use the day-10 ratings. Both predictions therefore compare the
// skills of day 14, the last day anyone played.
func TestWinProbability_Reference(t *testing.T) {
	t.Parallel()

	for _, vector := range referenceVectors {
		t.Run(vector.name, func(t *testing.T) {
			t.Parallel()

			fitted := fitEvenHistory(t, vector.drift)

			for _, expected := range vector.predictions {
				black, blackPlayed := fitted.On(expected.black, 14)

				white, whitePlayed := fitted.On(expected.white, 14)
				if !blackPlayed || !whitePlayed {
					t.Fatalf("On(%d, 14) or On(%d, 14): player did not play on day 14", expected.black, expected.white)
				}

				probability := WinProbability(black, white)

				probabilityGap := math.Abs(probability - expected.probability)
				if probabilityGap > probabilityTol {
					t.Errorf("P(black %d, white %d) = %.12f, want %.12f (off by %g)",
						expected.black, expected.white, probability, expected.probability, probabilityGap)
				}

				t.Logf("P(black %d, white %d): largest deviation %g", expected.black, expected.white, probabilityGap)
			}
		})
	}
}
