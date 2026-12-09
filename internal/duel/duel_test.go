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

// period is a record of one rating period a stub was asked to rate.
type period struct {
	player    skill
	opponents []skill
	outcomes  []rating.Outcome
}

// stub rates periods by recording them and returning a skill that carries the
// player's rating plus the outcome's points.
type stub struct {
	periods []period
	fail    map[int]error // steps that report an error instead, counted from 1
}

// rate records one period and returns its result.
func (s *stub) rate(player skill, opponents []skill, outcomes []rating.Outcome) (skill, error) {
	s.periods = append(s.periods, period{player: player, opponents: opponents, outcomes: outcomes})
	if err, failing := s.fail[len(s.periods)]; failing {
		return skill{}, err
	}

	return skill{rating: player.rating + int(outcomes[0].Points()*2)}, nil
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
		{player: skill{1}, opponents: []skill{{2}}, outcomes: []rating.Outcome{rating.Win}},
		{player: skill{2}, opponents: []skill{{1}}, outcomes: []rating.Outcome{rating.Loss}},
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

// TestCheckPlayers checks that the player and every opponent are validated
// and that the failing one is named.
func TestCheckPlayers(t *testing.T) {
	t.Parallel()

	player, opponents := skill{1}, []skill{{2}, {3}}
	if err := CheckPlayers(player, opponents, reject()); err != nil {
		t.Errorf("CheckPlayers of valid skills = %v, want no error", err)
	}

	if err := CheckPlayers(
		player,
		opponents,
		reject(1),
	); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "player:") {
		t.Errorf("CheckPlayers of a rejected player = %v, want the error naming the player", err)
	}

	if err := CheckPlayers(
		player,
		opponents,
		reject(3),
	); !errors.Is(err, errSkill) ||
		!strings.Contains(err.Error(), "opponent 1:") {
		t.Errorf("CheckPlayers of a rejected opponent = %v, want the error naming the opponent", err)
	}
}

// TestCheckOutcomes checks that win, draw and loss pass and any other outcome
// is rejected with its position.
func TestCheckOutcomes(t *testing.T) {
	t.Parallel()

	valid := []rating.Outcome{rating.Win, rating.Draw, rating.Loss}
	if err := CheckOutcomes(valid); err != nil {
		t.Errorf("CheckOutcomes of %v = %v, want no error", valid, err)
	}

	err := CheckOutcomes([]rating.Outcome{rating.Win, rating.Outcome(7)})
	if !errors.Is(err, rating.ErrUnsupported) || !strings.Contains(err.Error(), "outcome 1 is outcome(7)") {
		t.Errorf("CheckOutcomes of an unknown outcome = %v, want ErrUnsupported naming it", err)
	}
}

// TestCheckIdle checks that a negative number of periods and an unusable
// player are rejected, and zero periods and a positive number are not.
func TestCheckIdle(t *testing.T) {
	t.Parallel()

	for _, periods := range []int{0, 1, 30} {
		if err := CheckIdle(skill{1}, periods, reject(), errInvalid); err != nil {
			t.Errorf("CheckIdle with %d periods = %v, want no error", periods, err)
		}
	}

	err := CheckIdle(skill{1}, -1, reject(), errInvalid)
	if !errors.Is(err, errInvalid) || !strings.Contains(err.Error(), "periods is -1") {
		t.Errorf("CheckIdle with -1 periods = %v, want the sentinel naming the count", err)
	}

	if err := CheckIdle(skill{1}, 1, reject(1), errInvalid); !errors.Is(err, errSkill) {
		t.Errorf("CheckIdle of a rejected player = %v, want the check's error", err)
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
