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

// declining declines every prediction with rating.ErrUnsupported.
type declining struct{ correct }

func (declining) ExpectedScore(skills []score) ([]float64, error) {
	return nil, fmt.Errorf("%w: %d sides", rating.ErrUnsupported, len(skills))
}

// failingPredictor fails to predict three-side matches for an unrelated reason.
type failingPredictor struct{ correct }

func (p failingPredictor) ExpectedScore(skills []score) ([]float64, error) {
	if len(skills) == 3 {
		return nil, fmt.Errorf("prediction failed for %d sides", len(skills))
	}

	return p.correct.ExpectedScore(skills)
}

// bradleyTerry is the Bradley-Terry win probability that a beats b.
func bradleyTerry(a, b score) float64 { return 1 / (1 + math.Exp(b.Score() - a.Score())) }

// noDraws is a draw probability of zero.
func noDraws(a, b score) float64 { return 0 }

// capped caps the Bradley-Terry probability at 0.4, so equal skills are not a coin flip.
func capped(a, b score) float64 { return math.Min(0.4, bradleyTerry(a, b)) }

// reversed swaps the Bradley-Terry arguments, so the loser of a duel is the favourite.
func reversed(a, b score) float64 { return 1 / (1 + math.Exp(a.Score() - b.Score())) }

// firstSideDraws answers 0.25 only when the first side has the higher score.
func firstSideDraws(a, b score) float64 {
	if a.Score() > b.Score() {
		return 0.25
	}

	return 0
}

// winPredictorControl implements rating.WinPredictor with two swappable formulas.
type winPredictorControl struct {
	correct
	win  func(a, b score) float64
	draw func(a, b score) float64
}

func (p winPredictorControl) WinProbability(a, b score) float64 { return p.win(a, b) }

func (p winPredictorControl) DrawProbability(a, b score) float64 { return p.draw(a, b) }

// winPredictor builds a win predictor control from a win and a draw formula.
func winPredictor(win, draw func(a, b score) float64) winPredictorControl {
	return winPredictorControl{correct: newCorrect(), win: win, draw: draw}
}

// failedCases runs the suite without failing t and returns the sorted names
// of the cases that reported a violation, each once however many violations
// it reported.
func failedCases(t *testing.T, system rating.System[score], options ...Option) []string {
	t.Helper()

	var failures []string
	Assert(t, system, append(options, Collect(&failures))...)

	names := make([]string, 0, len(failures))

	for _, failure := range failures {
		name, _, _ := strings.Cut(failure, ":")
		names = append(names, strings.TrimSpace(name))
	}

	slices.Sort(names)

	return slices.Compact(names)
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

var rejections = []struct {
	name   string
	system rating.System[score]
	want   []string
}{
	// Only the result is written over the inputs; every result is still correct.
	{"mutates inputs", mutator{newCorrect()}, []string{"inputs unchanged"}},
	// Every Rate returns one result too few: all five cases that rate a match fail; the predictor does not rate.
	{"wrong result length", shortResult{newCorrect()}, []string{
		"inputs unchanged", "mirror", "three sides", "tie is symmetric", "win rewards",
	}},
	// Only the two-sided order is swapped, so the tie (equal scores) and every three-side match stay correct.
	{"loser rewarded", swapped{newCorrect()}, []string{"win rewards"}},
	// Only ties change, and by different amounts per side; mirror rates wins only.
	{"asymmetric tie", lopsidedTie{newCorrect()}, []string{"three sides", "tie is symmetric"}},
	// Only the errors of invalid matches are dropped; every valid rating is as correct's.
	{"no validation", trusting{newCorrect()}, []string{"invalid matches"}},
	// NaN compares false everywhere, except in win rewards, where both "unchanged" tests stay false too, and in the checks on errors.
	{"NaN newcomer", nanNewcomer{newCorrect()}, []string{
		"inputs unchanged", "mirror", "newcomer", "three sides", "tie is symmetric",
	}},
	// WinProbability is capped below a coin flip, for equal skills and after the win alike.
	{"capped win probability", winPredictor(capped, noDraws), []string{"win predictor"}},
	// WinProbability reverses the Bradley-Terry formula, so the rated winner is predicted below a coin flip.
	{"reversed favourite", winPredictor(reversed, noDraws), []string{"win predictor"}},
	// DrawProbability answers for the first, higher-scored side only, so the pair differs per order.
	{"one-sided draws", winPredictor(bradleyTerry, firstSideDraws), []string{"win predictor"}},
}

func TestAssert_Rejects(t *testing.T) {
	t.Parallel()

	for _, c := range rejections {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assertCases(t, failedCases(t, c.system), c.want...)
		})
	}
}

func TestAssert_SideAdvantage(t *testing.T) {
	t.Parallel()

	system := newHomeAdvantage()
	// Declared, the tie symmetry checks are skipped and every other case passes.
	assertCases(t, failedCases(t, system, SideAdvantage()))
	// Undeclared, exactly the two tie symmetry cases fail: win rewards and mirror are unaffected by the draw.
	assertCases(t, failedCases(t, system), "three sides", "tie is symmetric")
}

func TestAcceptsDeclinedPrediction(t *testing.T) {
	t.Parallel()

	assertCases(t, failedCases(t, declining{newCorrect()}))
	// An error that does not wrap ErrUnsupported is a defect of the predictor.
	assertCases(t, failedCases(t, failingPredictor{newCorrect()}), "predictor")
}
