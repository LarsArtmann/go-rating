package ratingtest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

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
	recover func(t testing.TB) // runs Recovery at wantCorrelation
}

// both returns a case that runs Assert and Recovery on system.
func both[S rating.Skill](name string, system rating.System[S], options ...Option) systemCase {
	return systemCase{
		name:    name,
		conform: func(t *testing.T) { assertNoViolation(t, system, options...) },
		recover: func(t testing.TB) { Recovery(t, system, wantCorrelation) },
	}
}

// assertNoViolation runs the suite on system and fails t listing every
// violation it collects.
func assertNoViolation[S rating.Skill](t *testing.T, system rating.System[S], options ...Option) {
	t.Helper()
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
	cases := []systemCase{
		both("Elo default", elo.Default()),
		// A draw between equal skills moves the home side up and the guest
		// side down, as a home advantage means, so the tie checks are waived.
		both("Elo home advantage 50", configured(elo.New(elo.HomeAdvantage(50))), SideAdvantage()),
		both("Glicko default", glicko.Default()),
		both("Glicko-2 default", glicko2.Default()),
		both("TrueSkill default", trueskill.Default()),
		both("TrueSkill draw probability 0.5", configured(trueskill.New(trueskill.DrawProbability(0.5)))),
	}
	for _, model := range []openskill.Model{
		openskill.PlackettLuce, openskill.BradleyTerryFull, openskill.BradleyTerryPartial,
		openskill.ThurstoneMostellerFull, openskill.ThurstoneMostellerPartial,
	} {
		cases = append(cases, both("OpenSkill "+model.String(), configured(openskill.New(model))))
	}
	return cases
}

func TestSystems_Conform(t *testing.T) {
	for _, c := range shipped() {
		t.Run(c.name, c.conform)
	}
}

func TestSystems_Recover(t *testing.T) {
	for _, c := range shipped() {
		t.Run(c.name, func(t *testing.T) {
			if !reportsFailure(c.recover) {
				t.Errorf("Recovery reported no failure, so the system recovered the ranking to a correlation of at least %v; want a failure below it", wantCorrelation)
			}
		})
	}
}

// reportsFailure runs fn on a recorder and reports whether it failed it.
func reportsFailure(fn func(t testing.TB)) bool {
	return (&recoveryRecorder{}).run(fn)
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

func TestRecovery_Controls(t *testing.T) {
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
			fn := func(t testing.TB) { Recovery(t, c.system, wantCorrelation) }
			if got := reportsFailure(fn); got != c.rejects {
				t.Errorf("Recovery reported a failure = %v, want %v", got, c.rejects)
			}
		})
	}
}

// recoveryAbort unwinds a function that called Fatal or FailNow on a recorder.
type recoveryAbort struct{}

// recoveryRecorder wraps a testing.TB, keeps the failures reported to it
// instead of failing a test and lists them, so that a check can observe
// whether a helper rejects a system. Fatal and FailNow unwind with
// recoveryAbort; every other method goes to the wrapped testing.TB.
type recoveryRecorder struct {
	testing.TB
	failures []string
}

// run calls fn with r and reports whether fn reported a failure.
func (r *recoveryRecorder) run(fn func(t testing.TB)) (failed bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(recoveryAbort); !ok {
				panic(p)
			}
			failed = true
		}
	}()
	fn(r)
	return len(r.failures) > 0
}

func (r *recoveryRecorder) note(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func (r *recoveryRecorder) Error(args ...any) { r.note("%s", fmt.Sprint(args...)) }

func (r *recoveryRecorder) Errorf(format string, args ...any) { r.note(format, args...) }

func (r *recoveryRecorder) Fatal(args ...any) { r.Error(args...); panic(recoveryAbort{}) }

func (r *recoveryRecorder) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
	panic(recoveryAbort{})
}

func (r *recoveryRecorder) Fail() { r.note("failed") }

func (r *recoveryRecorder) FailNow() { panic(recoveryAbort{}) }
