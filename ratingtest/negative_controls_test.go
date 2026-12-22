// This file holds the negative controls of the conformance suite: the table of
// broken systems with the cases they must fail and the options they are
// checked under, and the tests that feed them to Assert.

package ratingtest

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// rejections lists the negative controls of the suite: each broken system, the
// options it is checked under, and the cases that must report a violation. A
// control that is checked under an option proves that a case the option skips
// does not end the suite before a later case reports.
var rejections = []struct {
	name    string
	system  rating.System[score]
	options []Option
	want    []string
}{
	// Only the result is written over the inputs; every result is still correct.
	{name: "mutates inputs", system: mutator{newCorrect()}, want: []string{"inputs unchanged"}},
	// Every Rate returns one result too few: all five cases that rate a match fail; the predictor does not rate.
	{
		name:   "wrong result length",
		system: shortResult{newCorrect()},
		want:   []string{"inputs unchanged", "mirror", "three sides", "tie is symmetric", "win rewards"},
	},
	// Only the two-sided order is swapped, so the tie (equal scores) and every three-side match stay correct.
	{name: "loser rewarded", system: swapped{newCorrect()}, want: []string{"win rewards"}},
	// Only ties change, and by different amounts per side; mirror rates wins only.
	{
		name:   "asymmetric tie",
		system: lopsidedTie{newCorrect()},
		want:   []string{"three sides", "tie is symmetric"},
	},
	// Only the errors of invalid matches are dropped; every valid rating is as correct's.
	{name: "no validation", system: trusting{newCorrect()}, want: []string{"invalid matches"}},
	// NaN compares false everywhere, except in win rewards, where both "unchanged" tests stay false too, and in the checks on errors.
	{
		name:   "NaN newcomer",
		system: nanNewcomer{newCorrect()},
		want:   []string{"inputs unchanged", "mirror", "newcomer", "three sides", "tie is symmetric"},
	},
	// WinProbability is capped below a coin flip, for equal skills and after the win alike.
	{name: "capped win probability", system: winPredictor(capped, noDraws), want: []string{"win predictor"}},
	// WinProbability reverses the Bradley-Terry formula, so the rated winner is predicted below a coin flip.
	{name: "reversed favourite", system: winPredictor(reversed, noDraws), want: []string{"win predictor"}},
	// DrawProbability answers for the first, higher-scored side only, so the pair differs per order.
	{
		name:   "one-sided draws",
		system: winPredictor(bradleyTerry, firstSideDraws),
		want:   []string{"win predictor"},
	},
	// DrawProbability answers NaN for equal skills, which is neither below 0 nor above 1.
	{name: "NaN draw probability", system: winPredictor(bradleyTerry, nanDraw), want: []string{"win predictor"}},
	// Declared, both tie checks are skipped; the mutation is still reported after the first skip.
	{
		name:    "mutates inputs with a side advantage",
		system:  mutator{correct{newHomeAdvantage()}},
		options: []Option{SideAdvantage()},
		want:    []string{"inputs unchanged"},
	},
	// Declared with two sides, the three-side tie is skipped and the inputs are still checked, on two sides.
	{
		name:    "mutates two-sided inputs",
		system:  mutator{correct{twoSided{newCorrect()}}},
		options: []Option{Sides(2)},
		want:    []string{"inputs unchanged"},
	},
	// The skipped three-side tie must not end the suite before the dropped errors are reported.
	{
		name:    "trusting two-sided system",
		system:  trusting{correct{twoSided{newCorrect()}}},
		options: []Option{Sides(2)},
		want:    []string{"invalid matches"},
	},
}

func TestAssert_Rejects(t *testing.T) {
	t.Parallel()

	for _, c := range rejections {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assertCases(t, failedCases(t, c.system, c.options...), c.want...)
		})
	}
}

// TestAssert_NilSystem checks that a nil system is reported like a violation:
// Assert promises to return normally instead of panicking.
func TestAssert_NilSystem(t *testing.T) {
	t.Parallel()

	assertCases(t, failedCases(t, nil), "nil system")
}
