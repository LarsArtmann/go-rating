// Package ratingtest provides a conformance suite for rating systems, in the
// style of the standard library's httptest: Assert runs a system through the
// checks that define the rating.System contract, and a system passes the
// suite when the tests it runs report no violations.
package ratingtest

import (
	"fmt"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

const (
	// scoreTolerance is the largest relative score difference treated as equal.
	scoreTolerance = 1e-12

	// defaultSides is the largest number of sides a system is expected to rate
	// when no Sides option is given.
	defaultSides = 3
)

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
	t.Helper() // a collected violation never reaches t, so this is harmless

	cfg := config{sides: defaultSides, sideAdvantage: false, failures: nil}
	for _, option := range options {
		option(&cfg)
	}

	a, b := system.Newcomer(), system.Newcomer()

	for _, step := range []struct {
		name  string
		check func(*reporter)
	}{
		{"newcomer", func(r *reporter) { checkNewcomer(r, a, b) }},
		{"win rewards", func(r *reporter) { checkWinRewards(r, system, a, b) }},
		{"tie is symmetric", func(r *reporter) { checkTie(r, system, a, 2, cfg) }},
		{"inputs unchanged", func(r *reporter) { checkInputsUnchanged(r, system, a, cfg.sides) }},
		{"three sides", func(r *reporter) { checkTie(r, system, a, defaultSides, cfg) }},
		{"mirror", func(r *reporter) { checkMirror(r, system, a, b) }},
		{"invalid matches", func(r *reporter) { checkInvalidMatches(r, system, a, b) }},
		{"predictor", func(r *reporter) { checkPredictor(r, system, a, cfg.sides) }},
		{"win predictor", func(r *reporter) { checkWinPredictor(r, system, a) }},
	} {
		perform(t, &reporter{t: t, name: step.name, failures: cfg.failures}, step.check)
	}
}
