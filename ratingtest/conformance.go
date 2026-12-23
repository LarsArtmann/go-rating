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
// sides differently and the mirror of a match is not the mirrored result; the
// suite then skips its tie symmetry checks and the mirror.
func SideAdvantage() Option {
	return func(c *config) { c.sideAdvantage = true }
}

// reporter routes every violation of one case to the test or to Collect's slice.
type reporter struct {
	t        testing.TB // the subtest of the case; nil while collecting
	name     string
	failures *[]string
}

// newReporter returns the reporter of one named case: a violation fails the
// test that runs the suite as a subtest, or goes to failures when the Collect
// option gave a slice. Only perform hands it the subtest.
func newReporter(name string, failures *[]string) *reporter {
	return &reporter{t: nil, name: name, failures: failures}
}

func (r *reporter) errorf(format string, args ...any) {
	if r.failures != nil {
		*r.failures = append(*r.failures, r.name+": "+fmt.Sprintf(format, args...))

		return
	}

	r.t.Helper()
	r.t.Errorf(format, args...)
}

// skip ends the check because it does not apply to the system: it skips only
// the subtest of the case, and records nothing while collecting, so that the
// other cases still run.
func (r *reporter) skip(reason string) {
	if r.t == nil {
		return
	}

	r.t.Skip(reason)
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

// namedCheck is one case of the suite: its name and the check that runs it.
type namedCheck struct {
	name  string
	check func(*reporter)
}

// steps returns the cases of the suite in the order Assert runs them, bound to
// system, its newcomer skill and the options.
func steps[S rating.Skill](system rating.System[S], cfg config) []namedCheck {
	a, b := system.Newcomer(), system.Newcomer()

	return []namedCheck{
		{name: "newcomer", check: func(r *reporter) { checkNewcomer(r, a, b) }},
		{name: "win rewards", check: func(r *reporter) { checkWinRewards(r, system, a, b) }},
		{name: "tie is symmetric", check: func(r *reporter) { checkTie(r, system, a, 2, cfg) }},
		{name: "inputs unchanged", check: func(r *reporter) { checkInputsUnchanged(r, system, a, cfg.sides) }},
		{name: "three sides", check: func(r *reporter) { checkTie(r, system, a, defaultSides, cfg) }},
		{name: "mirror", check: func(r *reporter) { checkMirror(r, system, a, b, cfg) }},
		{name: "invalid matches", check: func(r *reporter) { checkInvalidMatches(r, system, a, b) }},
		{name: "predictor", check: func(r *reporter) { checkPredictor(r, system, a, cfg.sides) }},
		{name: "win predictor", check: func(r *reporter) { checkWinPredictor(r, system, a) }},
	}
}

// Assert verifies that system keeps the rating.System contract. Every
// violation is reported through t as a failed subtest, or recorded by the
// Collect option; a case that does not apply to the system skips its subtest
// and records nothing. Assert never panics and always returns normally: a nil
// system is reported like a violation. By default the system is expected to
// rate matches of up to three sides.
func Assert[S rating.Skill](t *testing.T, system rating.System[S], options ...Option) {
	t.Helper() // a collected violation never reaches t, so this is harmless

	cfg := config{sides: defaultSides, sideAdvantage: false, failures: nil}
	for _, option := range options {
		option(&cfg)
	}

	if system == nil {
		perform(t, newReporter("nil system", cfg.failures), reportNilSystem)

		return
	}

	for _, c := range steps(system, cfg) {
		perform(t, newReporter(c.name, cfg.failures), c.check)
	}
}

// reportNilSystem reports a system that is nil: no case can run on it.
func reportNilSystem(r *reporter) {
	r.errorf("no case can run on a system that is nil")
}
