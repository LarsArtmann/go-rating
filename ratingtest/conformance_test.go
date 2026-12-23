package ratingtest

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// score is the skill of the test systems: a plain point estimate.
type score struct{ value float64 }

func (s score) Score() float64 { return s.value }

// onePoint is a two-sided system that moves the winner one point up and the
// loser one point down; a draw changes nothing. Pairwise extends it to more sides.
type onePoint struct{}

func (onePoint) Newcomer() score { return score{} }

func (d onePoint) Rate(skills []score, m rating.Match) ([]score, error) {
	if len(skills) != 2 {
		return nil, fmt.Errorf("%w: %d sides", rating.ErrUnsupported, len(skills))
	}

	if err := rating.CheckMatch([]int{1, 1}, m); err != nil {
		return nil, err
	}

	outcome := rating.Win
	if m.Ranks != nil && m.Ranks[0] == m.Ranks[1] {
		outcome = rating.Draw
	}

	a, b, err := d.Duel(skills[0], skills[1], outcome)

	return []score{a, b}, err
}

func (onePoint) Duel(a, b score, outcome rating.Outcome) (score, score, error) {
	switch outcome {
	case rating.Win:
		return score{a.value + 1}, score{b.value - 1}, nil
	case rating.Loss:
		return score{a.value - 1}, score{b.value + 1}, nil
	}

	return a, b, nil
}

// correct keeps the whole rating.System contract.
type correct struct{ rating.System[score] }

func newCorrect() correct { return correct{rating.Pairwise[score](onePoint{})} }

// ExpectedScore predicts an equal share of the points for a duel or a
// three-side match and nothing else.
func (correct) ExpectedScore(skills []score) ([]float64, error) {
	if len(skills) != 2 && len(skills) != 3 {
		return nil, fmt.Errorf("%w: %d sides", rating.ErrUnsupported, len(skills))
	}

	got := make([]float64, len(skills))
	for i := range got {
		got[i] = 1 / float64(len(got))
	}

	return got, nil
}

// twoSided rejects every match of more than two sides.
type twoSided struct{ correct }

func (s twoSided) Rate(skills []score, m rating.Match) ([]score, error) {
	if len(skills) > 2 {
		return nil, fmt.Errorf("%w: %d sides", rating.ErrUnsupported, len(skills))
	}

	return s.correct.Rate(skills, m)
}

// mutator writes over the skills it is given.
type mutator struct{ correct }

func (s mutator) Rate(skills []score, m rating.Match) ([]score, error) {
	got, err := s.correct.Rate(skills, m)
	if err == nil {
		for i := range skills {
			skills[i] = score{value: 99}
		}
	}

	return got, err
}

// shortResult drops the last side from every result.
type shortResult struct{ correct }

func (s shortResult) Rate(skills []score, m rating.Match) ([]score, error) {
	got, err := s.correct.Rate(skills, m)
	if err != nil {
		return got, err
	}

	return got[:len(got)-1], nil
}

// swapped returns each two-sided result in reverse order, so the loser is rewarded.
type swapped struct{ correct }

func (s swapped) Rate(skills []score, m rating.Match) ([]score, error) {
	got, err := s.correct.Rate(skills, m)
	if err == nil && len(got) == 2 {
		return []score{got[1], got[0]}, nil
	}

	return got, err
}

// lopsidedTie lets the first side of a tie gain what the second loses.
type lopsidedTie struct{ correct }

func (s lopsidedTie) Rate(skills []score, m rating.Match) ([]score, error) {
	if tied(m.Ranks) {
		got := slices.Clone(skills)
		got[0], got[1] = score{skills[0].value + 0.5}, score{skills[1].value - 0.5}

		return got, nil
	}

	return s.correct.Rate(skills, m)
}

// tied reports whether every side shares the first side's rank.
func tied(ranks []int) bool {
	return len(ranks) >= 2 && slices.IndexFunc(ranks, func(r int) bool { return r != ranks[0] }) < 0
}

// trusting returns a nil error for every match, valid or not.
type trusting struct{ correct }

func (s trusting) Rate(skills []score, m rating.Match) ([]score, error) {
	got, _ := s.correct.Rate(skills, m)
	if got == nil {
		got = []score{}
	}

	return got, nil
}

// nanNewcomer starts every competitor at an unknown score.
type nanNewcomer struct{ correct }

func (nanNewcomer) Newcomer() score { return score{value: math.NaN()} }

// homeDraw is a duel whose first side, the home side, gains a point on a
// draw between equal skills; homeAdvantage makes it a system.
type homeDraw struct{ onePoint }

func (d homeDraw) Duel(a, b score, outcome rating.Outcome) (score, score, error) {
	if outcome == rating.Draw {
		return score{a.value + 1}, b, nil
	}

	return d.onePoint.Duel(a, b, outcome)
}

type homeAdvantage struct{ rating.System[score] }

func newHomeAdvantage() homeAdvantage {
	return homeAdvantage{rating.Pairwise[score](homeDraw{})}
}

// homeWin is a zero-sum duel whose first side, the home side, gains two
// points for a win where a win away from home gains one, so the mirror of a
// match is not the mirrored result; homeAdvantage makes it a system.
type homeWin struct{ onePoint }

func (d homeWin) Duel(a, b score, outcome rating.Outcome) (score, score, error) {
	switch outcome {
	case rating.Win:
		return score{a.value + 2}, score{b.value - 2}, nil
	case rating.Loss:
		return score{a.value - 1}, score{b.value + 1}, nil
	}

	return d.onePoint.Duel(a, b, outcome)
}

func newHomeWin() homeAdvantage {
	return homeAdvantage{rating.Pairwise[score](homeWin{})}
}

// declining declines every prediction with rating.ErrUnsupported.
type declining struct{ correct }

func (declining) ExpectedScore(skills []score) ([]float64, error) {
	return nil, fmt.Errorf("%w: %d sides", rating.ErrUnsupported, len(skills))
}

// failedCases runs the suite without failing t and returns the sorted names
// of the cases that reported a violation, each once however many violations
// it reported. The test fails when the suite skips it, so no control passes
// because a violation was never collected.
func failedCases(t *testing.T, system rating.System[score], options ...Option) []string {
	t.Helper()
	failIfSkipped(t)

	var failures []string
	Assert(t, system, append(slices.Clone(options), Collect(&failures))...)

	names := make([]string, 0, len(failures))

	for _, failure := range failures {
		name, _, _ := strings.Cut(failure, ":")
		names = append(names, strings.TrimSpace(name))
	}

	slices.Sort(names)

	return slices.Compact(names)
}

// failIfSkipped fails t when it ends skipped: the Collect mode of the suite
// records a violation and never skips the test, so a skip would hide one.
func failIfSkipped(t *testing.T) {
	t.Helper()

	t.Cleanup(func() {
		if t.Skipped() {
			t.Errorf("the conformance suite skipped the test: a case that does not apply must record nothing")
		}
	})
}

// assertCases fails t unless got equals want.
func assertCases(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("failed cases %q, want %q", got, want)
	}
}

func TestAssert_Passes(t *testing.T) {
	t.Parallel()

	for name, options := range map[string][]Option{"default": nil, "two sides": {Sides(2)}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assertCases(t, failedCases(t, newCorrect(), options...))
		})
	}

	// The positive control for the win predictor check must report no violation.
	t.Run("win predictor", func(t *testing.T) {
		t.Parallel()

		assertCases(t, failedCases(t, winPredictor(bradleyTerry, noDraws)))
	})
}

func TestAssert_SkipsThreeSideCases(t *testing.T) {
	t.Parallel()

	system := twoSided{newCorrect()}
	assertCases(t, failedCases(t, system, Sides(2)))
	// Without the declaration the suite runs its three-side cases, and the
	// system rejects the three-side tie and the three-side ranked match.
	assertCases(t, failedCases(t, system), "inputs unchanged", "three sides")
}

func TestAssert_SideAdvantage(t *testing.T) {
	t.Parallel()

	system := newHomeAdvantage()
	// Declared, the tie symmetry checks and the mirror are skipped and every other case passes.
	assertCases(t, failedCases(t, system, SideAdvantage()))
	assertCases(t, failedCases(t, newHomeWin(), SideAdvantage()))
	// Undeclared, the two tie symmetry cases fail for the draw and the mirror fails for the win: a draw leaves the mirror intact.
	assertCases(t, failedCases(t, system), "three sides", "tie is symmetric")
	assertCases(t, failedCases(t, newHomeWin()), "mirror")
}
