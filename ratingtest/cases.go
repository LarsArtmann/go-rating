// This file holds the cases of the conformance suite: one check per rule of the rating.System contract, and the helpers they share.

package ratingtest

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/larsartmann/go-rating/internal/mathx"
	"github.com/larsartmann/go-rating/rating"
)

// fairCoin is the probability of either of two equally likely outcomes.
const fairCoin = 0.5

// perform runs one check as a subtest, or plainly while collecting.
func perform(t *testing.T, r *reporter, check func(*reporter)) {
	t.Helper()

	if r.failures != nil {
		check(r)

		return
	}

	t.Run(r.name, func(t *testing.T) { r.t = t; check(r) })
}

func checkNewcomer(r *reporter, a, b rating.Skill) {
	if !reflect.DeepEqual(a, b) || !finite(a.Score()) {
		r.errorf("newcomers differ (%v vs %v) or their score is not finite: %v", a, b, a.Score())
	}
}

func checkWinRewards[S rating.Skill](r *reporter, system rating.System[S], a, b S) {
	got := two(r, system, []S{a, b}, rating.Match{}, "a win")
	if got == nil {
		return
	}

	if got[0].Score() <= a.Score() || got[1].Score() >= b.Score() {
		r.errorf(
			"win did not reward the winner and punish the loser: winner %v (was %v), loser %v (was %v)",
			got[0].Score(),
			a.Score(),
			got[1].Score(),
			b.Score(),
		)
	}
}

// tieRates rates a tie between n newcomers; nil means no result per side.
func tieRates[S rating.Skill](r *reporter, system rating.System[S], a S, n int) []S {
	got, err := system.Rate(newcomers(a, n), rating.Tie(n))
	if err != nil {
		r.errorf("Rate of a %d-side tie returned an error: %v", n, err)

		return nil
	} else if len(got) != n {
		r.errorf("Rate of a %d-side tie returned %d results, want %d", n, len(got), n)

		return nil
	}

	return got
}

// checkTie rates a tie between n newcomers on systems with symmetric ties.
func checkTie[S rating.Skill](r *reporter, system rating.System[S], a S, n int, cfg config) {
	if cfg.sideAdvantage || n > cfg.sides {
		r.skip("tie symmetry does not apply to this system")

		return
	}

	got := tieRates(r, system, a, n)
	for i := 1; i < len(got); i++ {
		if !nearlyEqual(got[0].Score(), got[i].Score()) {
			r.errorf("tied scores differ: side 0 has %v, side %d has %v", got[0].Score(), i, got[i].Score())
		}
	}
}

// checkInputsUnchanged rates a match between two or three sides, as many as
// the system declared: the first side wins and the other sides draw with each
// other. Rate must leave its inputs as they were and return one result per side.
func checkInputsUnchanged[S rating.Skill](r *reporter, system rating.System[S], a S, sides int) {
	skills := newcomers(a, min(sides, defaultSides))
	before := append([]S(nil), skills...)

	ranks := []int{0, 1}
	if len(skills) == defaultSides {
		ranks = append(ranks, 1)
	}

	got, err := system.Rate(skills, rating.Match{Ranks: ranks})
	if err != nil {
		r.errorf("Rate returned an error: %v", err)

		return
	}

	if !reflect.DeepEqual(skills, before) {
		r.errorf("Rate modified its input skills: got %v, want %v", skills, before)
	}

	if len(got) != len(skills) {
		r.errorf("Rate returned %d results for %d sides", len(got), len(skills))
	}
}

func checkMirror[S rating.Skill](r *reporter, system rating.System[S], a, b S, cfg config) {
	if cfg.sideAdvantage {
		r.skip("the mirror of a match moves the home side, so it does not apply to this system")

		return
	}

	won := two(r, system, []S{a, b}, rating.Match{}, "a win")
	if won == nil {
		return
	}

	loss := rating.Match{Ranks: []int{1, 0}}

	reversed := two(r, system, []S{won[1], won[0]}, loss, "the mirrored win")
	if reversed == nil {
		return
	}

	straight := two(r, system, []S{won[0], won[1]}, rating.Match{}, "the follow-up win")
	if straight == nil {
		return
	}

	reportMirrorGaps(r, straight, reversed)
}

// reportMirrorGaps reports every side whose score differs between the
// follow-up win and its mirror.
func reportMirrorGaps[S rating.Skill](r *reporter, straight, reversed []S) {
	for i := range straight {
		// The mirrored match lists the sides in the other order, so 1-i.
		if j := 1 - i; !nearlyEqual(straight[i].Score(), reversed[j].Score()) {
			r.errorf(
				"side %d got %v directly but %v with the input order mirrored",
				i,
				straight[i].Score(),
				reversed[j].Score(),
			)
		}
	}
}

func checkInvalidMatches[S rating.Skill](r *reporter, system rating.System[S], a, b S) {
	cases := []struct {
		name   string
		skills []S
		match  rating.Match
		want   error
	}{
		{"zero sides", []S{}, rating.Match{}, rating.ErrTooFewSides},
		{"one side", []S{a}, rating.Match{}, rating.ErrTooFewSides},
		{"rank count", []S{a, b}, rating.Match{Ranks: []int{0}}, rating.ErrRankCount},
		{"negative rank", []S{a, b}, rating.Match{Ranks: []int{0, -1}}, rating.ErrNegativeRank},
		{"outer weight count", []S{a, b}, rating.Match{Weights: [][]float64{{1}}}, rating.ErrWeightCount},
		{"inner weight count", []S{a, b}, rating.Match{Weights: [][]float64{{1}, {1, 1}}}, rating.ErrWeightCount},
		{"negative weight", []S{a, b}, rating.Match{Weights: [][]float64{{-1}, {1}}}, rating.ErrInvalidWeight},
		{"NaN weight", []S{a, b}, rating.Match{Weights: [][]float64{{math.NaN()}, {1}}}, rating.ErrInvalidWeight},
	}
	for _, c := range cases {
		got, err := system.Rate(c.skills, c.match)
		if err == nil {
			r.errorf("%s: Rate returned %v and no error, want %v", c.name, got, c.want)
		} else if !errors.Is(err, c.want) {
			r.errorf("%s: Rate returned %v, want %v", c.name, err, c.want)
		}
	}
}

func checkPredictor[S rating.Skill](r *reporter, system rating.System[S], a S, sides int) {
	predictor, ok := system.(rating.Predictor[S])
	if !ok {
		r.skip("system is not a rating.Predictor")

		return
	}

	for n := 2; n <= min(sides, defaultSides); n++ {
		checkExpectedScores(r, predictor, a, n)
	}

	if got, err := predictor.ExpectedScore([]S{a}); err == nil {
		r.errorf("ExpectedScore on a single side returned %v and no error", got)
	}
}

// checkExpectedScores checks the expected scores of n newcomers of equal skill.
func checkExpectedScores[S rating.Skill](r *reporter, predictor rating.Predictor[S], a S, n int) {
	got, err := predictor.ExpectedScore(newcomers(a, n))
	if errors.Is(err, rating.ErrUnsupported) {
		return // the system may decline to predict a match it cannot handle
	}

	if err != nil {
		r.errorf("ExpectedScore on %d newcomers returned an error: %v", n, err)

		return
	}

	if len(got) != n {
		r.errorf("ExpectedScore on %d newcomers returned %d values", n, len(got))

		return
	}

	for i, score := range got {
		if !finite(score) {
			r.errorf("expected score of side %d of %d is not finite: %v", i, n, score)
		}
	}
}

func checkWinPredictor[S rating.Skill](r *reporter, system rating.System[S], a S) {
	predictor, ok := system.(rating.WinPredictor[S])
	if !ok {
		r.skip("system is not a rating.WinPredictor")

		return
	}

	win := predictor.WinProbability(a, a)
	if !nearlyEqual(win, fairCoin) {
		r.errorf("WinProbability of equal skills %v and %v is %v, want %v", a, a, win, fairCoin)
	}

	draw := predictor.DrawProbability(a, a)
	if !finite(draw) || draw < 0 || draw > 1 {
		r.errorf("DrawProbability of equal skills %v and %v is %v, want a value in [0, 1]", a, a, draw)
	}

	checkRatedWin(r, system, predictor, a)
}

// checkRatedWin rates one win between two newcomers and checks the predictions
// for the winner against the loser.
func checkRatedWin[S rating.Skill](r *reporter, system rating.System[S], predictor rating.WinPredictor[S], a S) {
	rated := two(r, system, []S{a, a}, rating.Match{Ranks: []int{1, 0}}, "the win")
	if rated == nil {
		return
	}

	// Rank 0 is the best rank, so the side listed second is the winner.
	checkWinPredictions(r, predictor, rated[1], rated[0])
}

// checkWinPredictions checks the predictions for a winner against a loser.
func checkWinPredictions[S rating.Skill](r *reporter, predictor rating.WinPredictor[S], winner, loser S) {
	forward := predictor.WinProbability(winner, loser)
	backward := predictor.WinProbability(loser, winner)

	if !nearlyEqual(forward+backward, 1) {
		r.errorf("WinProbability of %v beating %v (%v) and of the reverse (%v) sum to %v, want 1",
			winner, loser, forward, backward, forward+backward)
	}

	if forward < fairCoin {
		r.errorf("WinProbability of %v beating %v is %v, want at least %v", winner, loser, forward, fairCoin)
	}

	draw, reversed := predictor.DrawProbability(winner, loser), predictor.DrawProbability(loser, winner)
	if !nearlyEqual(draw, reversed) {
		r.errorf("DrawProbability of %v and %v is %v, but %v in the other order", winner, loser, draw, reversed)
	}
}

// newcomers returns n copies of the newcomer skill.
func newcomers[S rating.Skill](a S, n int) []S {
	skills := make([]S, n)
	for i := range skills {
		skills[i] = a
	}

	return skills
}

// finite reports whether x is neither NaN nor infinite.
func finite(x float64) bool {
	return mathx.Finite(x)
}

// nearlyEqual reports whether x and y are equal within scoreTolerance, relative
// to the larger of their magnitudes.
func nearlyEqual(x, y float64) bool {
	return math.Abs(x-y) <= scoreTolerance*math.Max(1, math.Max(math.Abs(x), math.Abs(y)))
}
