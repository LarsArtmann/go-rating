package ratingtest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/glicko"
	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// wantCorrelation is the rank correlation a system must recover in Recovery.
const wantCorrelation = 0.8

// systemCase is one shipped rating system with the checks to run on it.
type systemCase struct {
	name    string
	conform func(t *testing.T) // fails t on every violation of the suite
	recover func(t *testing.T) // runs Recovery at wantCorrelation
	zero    rating.Any         // the zero value of the system's kind, which no constructor built
}

// both returns a case that runs Assert and Recovery on system, and it also
// lists the zero value of the system's kind, which no constructor built.
func both[S rating.Skill](name string, system rating.System[S], zero rating.Any, options ...Option) systemCase {
	return systemCase{
		name: name,
		conform: func(t *testing.T) {
			t.Helper()

			assertNoViolation(t, system, options...)
		},
		recover: func(t *testing.T) {
			t.Helper()

			Recovery(t, system, wantCorrelation)
		},
		zero: zero,
	}
}

// assertNoViolation runs the suite on system and fails t listing every
// violation it collects, and when the suite skips the test instead.
func assertNoViolation[S rating.Skill](t *testing.T, system rating.System[S], options ...Option) {
	t.Helper()
	failIfSkipped(t)

	var failures []string
	Assert(t, system, append(slices.Clone(options), Collect(&failures))...)

	if len(failures) > 0 {
		t.Errorf("the conformance suite reported %d violations:\n%s",
			len(failures), strings.Join(failures, "\n"))
	}
}

// configured returns a system and panics on the error New returned.
func configured[S any](system S, err error) S {
	if err != nil {
		panic(err)
	}

	return system
}

// shipped lists every rating system the library ships, at its default
// settings or with the one option named.
func shipped() []systemCase {
	named := []systemCase{
		both("Elo default", elo.Default(), rating.Erase(new(elo.Elo))),
		// A draw between equal skills moves the home side up and the guest
		// side down, as a home advantage means, so the tie checks are waived.
		both(
			"Elo home advantage 50",
			configured(elo.New(elo.HomeAdvantage(50))),
			rating.Erase(new(elo.Elo)),
			SideAdvantage(),
		),
		// The FIDE bands keep the K factor of both newcomers equal, so a tie
		// between them moves them equally and needs no waiver.
		both(
			"Elo FIDE bands",
			configured(elo.New(elo.FIDEBands()...)),
			rating.Erase(new(elo.Elo)),
		),
		both("Glicko default", glicko.Default(), rating.Erase(new(glicko.Glicko))),
		both("Glicko-2 default", glicko2.Default(), rating.Erase(new(glicko2.Glicko2))),
		both("TrueSkill default", trueskill.Default(), rating.Erase(new(trueskill.TrueSkill))),
		both(
			"TrueSkill draw probability 0.5",
			configured(trueskill.New(trueskill.DrawProbability(0.5))),
			rating.Erase(new(trueskill.TrueSkill)),
		),
		both("OpenSkill ThurstoneMostellerFull at Epsilon 0",
			configured(openskill.New(openskill.ThurstoneMostellerFull, openskill.Epsilon(0))),
			rating.Erase(new(openskill.OpenSkill)),
		),
		both("OpenSkill ThurstoneMostellerPartial at Epsilon 0.5",
			configured(openskill.New(openskill.ThurstoneMostellerPartial, openskill.Epsilon(0.5))),
			rating.Erase(new(openskill.OpenSkill)),
		),
		both("OpenSkill BradleyTerryPartial at PairingWindow 1",
			configured(openskill.New(openskill.BradleyTerryPartial, openskill.PairingWindow(1))),
			rating.Erase(new(openskill.OpenSkill)),
		),
	}
	models := []openskill.Model{
		openskill.PlackettLuce, openskill.BradleyTerryFull, openskill.BradleyTerryPartial,
		openskill.ThurstoneMostellerFull, openskill.ThurstoneMostellerPartial,
	}
	cases := make([]systemCase, 0, len(named)+len(models))
	cases = append(cases, named...)

	for _, model := range models {
		cases = append(
			cases,
			both("OpenSkill "+model.String(), configured(openskill.New(model)), rating.Erase(new(openskill.OpenSkill))),
		)
	}

	return cases
}

func TestSystems_Conform(t *testing.T) {
	t.Parallel()

	for _, c := range shipped() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			c.conform(t)
		})
	}
}

func TestSystems_Recover(t *testing.T) {
	t.Parallel()

	for _, c := range shipped() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			c.recover(t)
		})
	}
}

// TestSystems_ZeroValue checks that the zero value of every shipped system,
// which no constructor built, is rejected by Rate with the package's invalid
// option error.
func TestSystems_ZeroValue(t *testing.T) {
	t.Parallel()

	for _, c := range shipped() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			skills := []rating.Skill{c.zero.Newcomer(), c.zero.Newcomer()}
			_, err := c.zero.Rate(skills, rating.Match{})

			if err == nil || !strings.HasSuffix(errorfamily.Code(err), ".invalid_option") {
				t.Fatalf("Rate on the zero value returned %v, want an error whose code ends in .invalid_option", err)
			}
		})
	}
}

// deafSystem learns nothing: Rate returns its inputs unchanged.
type deafSystem struct{ correct }

func (deafSystem) Rate(skills []score, _ rating.Match) ([]score, error) { return skills, nil }

// invertedSystem rewards the loser: it reverses every two-sided result.
type invertedSystem struct{ correct }

func (s invertedSystem) Rate(skills []score, m rating.Match) ([]score, error) {
	got, err := s.correct.Rate(skills, m)
	if err == nil && len(got) == 2 {
		return []score{got[1], got[0]}, nil
	}

	return got, err
}

// rejected reports whether Recovery fails on system when it runs on a
// recorder; a check that ends the test with Fatal or FailNow counts.
func rejected(t *testing.T, system rating.System[score]) bool {
	t.Helper()
	r := &recoveryRecorder{TB: t}
	fn := func(tb testing.TB) {
		tb.Helper()

		Recovery(tb, system, wantCorrelation)
	}

	return r.run(fn)
}

func TestRecovery_Controls(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		system  rating.System[score]
		rejects bool // whether Recovery must report a failure
	}{
		{"correct system recovers", newCorrect(), false},
		{"deaf system", deafSystem{newCorrect()}, true},
		{"loser rewarded", invertedSystem{newCorrect()}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if got := rejected(t, c.system); got != c.rejects {
				t.Errorf("Recovery reported a failure = %v, want %v", got, c.rejects)
			}
		})
	}
}

// recoveryAbort unwinds a function that called Fatal or FailNow on a recorder.
type recoveryAbort struct{}

// recoveryRecorder wraps the testing.TB of the test that uses it, so that
// Helper and Log reach the real test, and keeps the failures reported to it
// in a list instead of failing the test; a check can then observe whether a
// helper rejects a system.
type recoveryRecorder struct {
	testing.TB

	failures []string
}

// run calls fn on r and reports whether fn reported a failure; it turns a
// recoveryAbort panic, which unwinds Fatal and FailNow, into a failure too.
func (r *recoveryRecorder) run(fn func(t testing.TB)) bool {
	failed := false

	func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(recoveryAbort); !ok {
					panic(p)
				}

				failed = true
			}
		}()

		fn(r)
	}()

	return failed || len(r.failures) > 0
}

func (r *recoveryRecorder) notef(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func (r *recoveryRecorder) Error(args ...any) { r.notef("%s", fmt.Sprint(args...)) }

func (r *recoveryRecorder) Errorf(format string, args ...any) { r.notef(format, args...) }

func (r *recoveryRecorder) Fail() { r.notef("failed") }

func (r *recoveryRecorder) Fatal(args ...any) { r.Error(args...); panic(recoveryAbort{}) }

func (r *recoveryRecorder) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
	panic(recoveryAbort{})
}

func (r *recoveryRecorder) FailNow() { r.Fail(); panic(recoveryAbort{}) }
