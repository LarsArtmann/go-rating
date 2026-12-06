// Package ratingtest provides a conformance suite for rating systems, in the
// style of the standard library's httptest: Assert runs a system through the
// checks that define the rating.System contract, and a system passes the
// suite when the tests it runs report no violations.
package ratingtest

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// scoreTolerance is the largest relative score difference treated as equal.
const scoreTolerance = 1e-12

// Option adjusts the conformance suite.
type Option func(*config)

type config struct {
	sides         int
	sideAdvantage bool
	failures      *[]string
}

// Sides declares the largest number of sides the system rates. Systems that
// only rate two-sided matches pass 2; the suite then skips its three-side checks.
func Sides(n int) Option {
	return func(c *config) { c.sides = n }
}

// Collect records violations in failures, one entry per failed case, instead
// of failing the test. It lets a test check that the suite rejects a broken system.
func Collect(failures *[]string) Option {
	return func(c *config) { c.failures = failures }
}

// SideAdvantage declares that the first side of a two-sided match has an
// advantage, so that a tie between equal skills legitimately changes the two
// sides differently; the suite then skips its tie symmetry checks.
func SideAdvantage() Option {
	return func(c *config) { c.sideAdvantage = true }
}

// reporter routes every violation of one case to the test or to Collect's slice.
type reporter struct {
	t        testing.TB // nil while collecting
	name     string
	failures *[]string
}

func (r *reporter) errorf(format string, args ...any) {
	if r.failures != nil {
		*r.failures = append(*r.failures, r.name+": "+fmt.Sprintf(format, args...))

		return
	}

	r.t.Helper()
	r.t.Errorf(format, args...)
}

// skip ends the check because it does not apply to the system.
func (r *reporter) skip(reason string) {
	if r.t != nil {
		r.t.Skip(reason) // a skipped check collects nothing
	}
}

func two[S rating.Skill](r *reporter, system rating.System[S], skills []S, m rating.Match, what string) []S {
	got, err := system.Rate(skills, m)
	if err != nil {
		r.errorf("Rate of %s returned an error: %v", what, err)

		return nil
	}

	if len(got) != 2 {
		r.errorf("Rate of %s returned %d results, want 2", what, len(got))
		got = nil
	}

	return got
}

// Assert verifies that system keeps the rating.System contract. Every
// violation is reported through t as a failed subtest, or recorded by the
// Collect option; Assert never panics and always returns normally. By default
// the system is expected to rate matches of up to three sides.
func Assert[S rating.Skill](t *testing.T, system rating.System[S], options ...Option) {
	cfg := config{sides: 3}
	for _, option := range options {
		option(&cfg)
	}

	if cfg.failures == nil { // while collecting, nothing reaches t
		t.Helper()
	}

	a, b := system.Newcomer(), system.Newcomer()

	for _, c := range []struct {
		name  string
		check func(*reporter)
	}{
		{"newcomer", func(r *reporter) { checkNewcomer(r, a, b) }},
		{"win rewards", func(r *reporter) { checkWinRewards(r, system, a, b) }},
		{"tie is symmetric", func(r *reporter) { checkTie(r, system, a, 2, cfg) }},
		{"inputs unchanged", func(r *reporter) { checkInputsUnchanged(r, system, a, cfg.sides) }},
		{"three sides", func(r *reporter) { checkTie(r, system, a, 3, cfg) }},
		{"mirror", func(r *reporter) { checkMirror(r, system, a, b) }},
		{"invalid matches", func(r *reporter) { checkInvalidMatches(r, system, a, b) }},
		{"predictor", func(r *reporter) { checkPredictor(r, system, a, cfg.sides) }},
		{"win predictor", func(r *reporter) { checkWinPredictor(r, system, a) }},
	} {
		perform(t, &reporter{name: c.name, failures: cfg.failures}, c.check)
	}
}

// perform runs one check as a subtest, or plainly while collecting.
func perform(t *testing.T, r *reporter, check func(*reporter)) {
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
		if !close(got[0].Score(), got[i].Score()) {
			r.errorf("tied scores differ: side 0 has %v, side %d has %v", got[0].Score(), i, got[i].Score())
		}
	}
}

func checkInputsUnchanged[S rating.Skill](r *reporter, system rating.System[S], a S, sides int) {
	if sides < 3 {
		r.skip("system rates at most two sides")

		return
	}

	skills := newcomers(a, 3)
	before := append([]S(nil), skills...)

	got, err := system.Rate(skills, rating.Match{Ranks: []int{0, 1, 1}})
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

func checkMirror[S rating.Skill](r *reporter, system rating.System[S], a, b S) {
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

	for i := range straight {
		// The mirrored match lists the sides in the other order, so 1-i.
		if j := 1 - i; !close(straight[i].Score(), reversed[j].Score()) {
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

	for n := 2; n <= min(sides, 3); n++ {
		got, err := predictor.ExpectedScore(newcomers(a, n))
		if errors.Is(err, rating.ErrUnsupported) {
			continue // the system may decline to predict a match it cannot handle
		}

		if err != nil {
			r.errorf("ExpectedScore on %d newcomers returned an error: %v", n, err)

			return
		}

		if len(got) != n {
			r.errorf("ExpectedScore on %d newcomers returned %d values", n, len(got))

			continue
		}

		for i, score := range got {
			if !finite(score) {
				r.errorf("expected score of side %d of %d is not finite: %v", i, n, score)
			}
		}
	}

	if got, err := predictor.ExpectedScore([]S{a}); err == nil {
		r.errorf("ExpectedScore on a single side returned %v and no error", got)
	}
}

func checkWinPredictor[S rating.Skill](r *reporter, system rating.System[S], a S) {
	predictor, ok := system.(rating.WinPredictor[S])
	if !ok {
		r.skip("system is not a rating.WinPredictor")

		return
	}

	win := predictor.WinProbability(a, a)
	if win < 0 || win > 1 {
		r.errorf("WinProbability of equal skills is %v, want a value in [0, 1]", win)
	}

	draw := predictor.DrawProbability(a, a)
	if draw < 0 || draw > 1 {
		r.errorf("DrawProbability of equal skills is %v, want a value in [0, 1]", draw)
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
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

// close reports whether x and y are equal within scoreTolerance, relative to
// the larger of their magnitudes.
func close(x, y float64) bool {
	return math.Abs(x-y) <= scoreTolerance*math.Max(1, math.Max(math.Abs(x), math.Abs(y)))
}
