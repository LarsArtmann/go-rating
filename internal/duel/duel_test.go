package duel

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/rating"
)

// errInvalid stands in for a system's ErrInvalidOption; the helpers only add
// where an error arose to an error that carries a code.
var errInvalid error = errorfamily.NewRejection("test.invalid", "invalid option")

// errSkill is the error the rejecting check reports.
var errSkill error = errorfamily.NewRejection("test.unusable_skill", "unusable skill")

// skill is a skill a stub can rate.
type skill struct {
	rating int
}

// Score returns the skill's rating as its point estimate.
func (s skill) Score() float64 { return float64(s.rating) }

// period is a record of one rating period a stub was asked to rate.
type period struct {
	player skill
	games  []Game[skill]
}

// stub rates periods by recording them and returning a skill that carries the
// player's rating plus the outcome's points.
type stub struct {
	periods []period
	fail    map[int]error // steps that report an error instead, counted from 1
}

// rate records one period and returns its result.
func (s *stub) rate(player skill, games ...Game[skill]) (skill, error) {
	s.periods = append(s.periods, period{player: player, games: games})
	if err, failing := s.fail[len(s.periods)]; failing {
		return skill{}, err
	}

	return skill{rating: player.rating + int(games[0].Outcome.Points()*2)}, nil
}

// pairDuel is a duel system for the RatePairwise test: its duels count
// themselves and rate a up one point for a win and down one for a loss.
type pairDuel struct {
	duels int
}

// Newcomer returns a skill with no rating.
func (pairDuel) Newcomer() skill { return skill{} }

// Duel rates a up one point for a win and down one for a loss, and b the
// other way around, and counts itself.
func (d *pairDuel) Duel(a, b skill, outcome rating.Outcome) (skill, skill, error) {
	change := map[rating.Outcome]int{rating.Win: 1, rating.Loss: -1}[outcome]
	d.duels++

	return skill{a.rating + change}, skill{b.rating - change}, nil
}

// Rate replays the match as one duel per ordered pair of sides.
func (d *pairDuel) Rate(skills []skill, m rating.Match) ([]skill, error) {
	return rating.Pairwise(d).Rate(skills, m)
}

// TestDuel checks that a duel rates a against b with the outcome and b against
// a with its opposite, and returns both results.
func TestDuel(t *testing.T) {
	t.Parallel()

	system := &stub{}

	a, b, err := Duel(skill{1}, skill{2}, rating.Win, system.rate)
	if err != nil {
		t.Fatalf("Duel: %v", err)
	}

	if a != (skill{3}) || b != (skill{2}) {
		t.Errorf("Duel = %v, %v; want the player's rating plus twice the points and minus none", a, b)
	}

	want := []period{
		{player: skill{1}, games: []Game[skill]{{Opponent: skill{2}, Outcome: rating.Win}}},
		{player: skill{2}, games: []Game[skill]{{Opponent: skill{1}, Outcome: rating.Loss}}},
	}
	if len(system.periods) != len(want) {
		t.Fatalf("Duel rated %d periods, want %d", len(system.periods), len(want))
	}

	for i := range want {
		if !reflect.DeepEqual(system.periods[i], want[i]) {
			t.Errorf("period %d = %+v, want %+v", i, system.periods[i], want[i])
		}
	}
}

// TestDuel_Failing checks that an error of either period is returned with no skills.
func TestDuel_Failing(t *testing.T) {
	t.Parallel()

	for _, failing := range []int{1, 2} {
		system := &stub{fail: map[int]error{failing: errSkill}}

		a, b, err := Duel(skill{1}, skill{2}, rating.Draw, system.rate)
		if !errors.Is(err, errSkill) || a != (skill{}) || b != (skill{}) {
			t.Errorf("Duel with period %d failing = %v, %v, %v; want the error and no skills", failing, a, b, err)
		}
	}
}

// reject is a check that rejects the given ratings.
func reject(ratings ...int) func(skill) error {
	return func(s skill) error {
		if slices.Contains(ratings, s.rating) {
			return errSkill
		}

		return nil
	}
}

// TestCheckSystem checks that the zero value of a system is rejected with the
// sentinel and that a built system is not.
func TestCheckSystem(t *testing.T) {
	t.Parallel()

	err := CheckSystem(&skill{}, errInvalid)
	if !errors.Is(err, errInvalid) || !strings.Contains(err.Error(), "the system is the zero value") {
		t.Errorf("CheckSystem of the zero value = %v, want the sentinel naming the zero value", err)
	}

	if err := CheckSystem(&skill{1}, errInvalid); err != nil {
		t.Errorf("CheckSystem of a built system = %v, want no error", err)
	}
}

// TestCheckPeriod checks that the player, every opponent and every outcome of
// a period are validated and that the failing one is named.
func TestCheckPeriod(t *testing.T) {
	t.Parallel()

	player, opponent := skill{1}, Game[skill]{Opponent: skill{2}, Outcome: rating.Draw}
	if err := CheckPeriod(player, []Game[skill]{opponent}, reject()); err != nil {
		t.Errorf("CheckPeriod of a valid period = %v, want no error", err)
	}

	rejected := []Game[skill]{opponent, {Opponent: skill{3}, Outcome: rating.Win}}
	if err := CheckPeriod(player, rejected, reject(1)); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "player:") {
		t.Errorf("CheckPeriod of a rejected player = %v, want the error naming the player", err)
	}

	if err := CheckPeriod(player, rejected, reject(3)); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "opponent 1:") {
		t.Errorf("CheckPeriod of a rejected opponent = %v, want the error naming the opponent", err)
	}

	unknown := []Game[skill]{opponent, {Opponent: skill{3}, Outcome: rating.Outcome(7)}}
	if err := CheckPeriod(player, unknown, reject()); !errors.Is(err, rating.ErrUnsupported) ||
		!strings.Contains(err.Error(), "game 1: outcome is 7") {
		t.Errorf("CheckPeriod of an unknown outcome = %v, want ErrUnsupported naming the game", err)
	}
}

// TestCheckOutcome checks that win, draw and loss pass and any other outcome
// is rejected with its value.
func TestCheckOutcome(t *testing.T) {
	t.Parallel()

	for _, outcome := range []rating.Outcome{rating.Win, rating.Draw, rating.Loss} {
		if err := CheckOutcome(outcome); err != nil {
			t.Errorf("CheckOutcome(%v) = %v, want no error", outcome, err)
		}
	}

	err := CheckOutcome(rating.Outcome(7))
	if !errors.Is(err, rating.ErrUnsupported) || !strings.Contains(err.Error(), "outcome is 7") {
		t.Errorf("CheckOutcome of an unknown outcome = %v, want ErrUnsupported naming it", err)
	}
}

// TestIdle checks that a negative number of periods and an unusable player are
// rejected, that zero periods return the player untouched, and that any other
// number goes through grow.
func TestIdle(t *testing.T) {
	t.Parallel()

	grow := func(player skill, periods int) skill {
		return skill{rating: player.rating + periods}
	}

	if idle, err := Idle(skill{1}, 0, reject(), errInvalid, grow); err != nil || idle != (skill{1}) {
		t.Errorf("Idle with 0 periods = %v, %v; want the player and no error", idle, err)
	}

	if idle, err := Idle(skill{1}, 30, reject(), errInvalid, grow); err != nil || idle != (skill{31}) {
		t.Errorf("Idle with 30 periods = %v, %v; want the grown player and no error", idle, err)
	}

	if _, err := Idle(skill{1}, -1, reject(), errInvalid, grow); !errors.Is(err, errInvalid) ||
		!strings.Contains(err.Error(), "periods is -1") {
		t.Errorf("Idle with -1 periods = %v, want the sentinel naming the count", err)
	}

	if _, err := Idle(skill{1}, 1, reject(1), errInvalid, grow); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "player:") {
		t.Errorf("Idle of a rejected player = %v, want the check's error naming the player", err)
	}
}

// TestCheckSides checks that two sides are the minimum, that every side is
// validated and that the failing side is named.
func TestCheckSides(t *testing.T) {
	t.Parallel()

	if err := CheckSides(
		[]skill{{1}},
		reject(),
	); !errors.Is(err, rating.ErrTooFewSides) ||
		!strings.Contains(err.Error(), "the match has 1 side") {
		t.Errorf("CheckSides of one side = %v, want ErrTooFewSides naming the count", err)
	}

	if err := CheckSides([]skill{{1}, {2}}, reject()); err != nil {
		t.Errorf("CheckSides of valid sides = %v, want no error", err)
	}

	if err := CheckSides(
		[]skill{{1}, {2}},
		reject(2),
	); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "side 1:") {
		t.Errorf("CheckSides of a rejected side = %v, want the error naming the side", err)
	}
}

// TestExpectedScores checks that every side's expected score is averaged over
// the other sides only, and that two sides get their one pairwise value.
func TestExpectedScores(t *testing.T) {
	t.Parallel()

	expected := func(_, other skill) float64 { return float64(other.rating) }

	got := ExpectedScores([]skill{{1}, {2}, {3}}, expected)
	if want := []float64{2.5, 2, 1.5}; !reflect.DeepEqual(got, want) {
		t.Errorf("ExpectedScores of three sides = %v, want %v", got, want)
	}

	if got = ExpectedScores([]skill{{5}, {7}}, expected); !reflect.DeepEqual(got, []float64{7, 5}) {
		t.Errorf("ExpectedScores of two sides = %v, want [7 5]", got)
	}
}

// TestRatePairwise checks that a rejected match returns the check's error
// before any duel is rated, that an accepted match is rated like a direct
// pairwise replay, and that an error of the replay comes back unchanged.
func TestRatePairwise(t *testing.T) {
	t.Parallel()

	system := &pairDuel{}

	got, err := RatePairwise(system, []skill{{1}, {2}}, rating.Match{}, func([]skill) error { return errInvalid })
	if !errors.Is(err, errInvalid) || got != nil {
		t.Errorf("RatePairwise of a rejected match = %v, %v; want the error and no skills", got, err)
	}

	if system.duels != 0 {
		t.Errorf("RatePairwise played %d duels for a rejected match, want none", system.duels)
	}

	accept := func([]skill) error { return nil }
	match := rating.Match{Ranks: []int{2, 0, 1}}

	want, err := rating.Pairwise(&pairDuel{}).Rate([]skill{{1}, {2}, {3}}, match)
	if err != nil {
		t.Fatalf("rating.Pairwise: %v", err)
	}

	rated, err := RatePairwise(&pairDuel{}, []skill{{1}, {2}, {3}}, match, accept)
	if err != nil || !reflect.DeepEqual(rated, want) {
		t.Errorf("RatePairwise of three sides = %v, %v; want the replay's skills with no error", rated, err)
	}

	got, err = RatePairwise(&pairDuel{}, []skill{{1}}, rating.Match{}, accept)
	if !errors.Is(err, rating.ErrTooFewSides) || got != nil {
		t.Errorf("RatePairwise of one side = %v, %v; want ErrTooFewSides and no skills", got, err)
	}
}
