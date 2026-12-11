// This file tests the rating period of the original Glicko system: the rejections of RatePeriod, a period without games, and the floor of the rating deviation.

package glicko

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestRatePeriod_Rejects checks every rule RatePeriod enforces.
func TestRatePeriod_Rejects(t *testing.T) {
	t.Parallel()

	valid := Skill{Rating: 1500, Deviation: 200}
	newcomer := Default().Newcomer()
	win := Game{Opponent: newcomer, Outcome: rating.Win}

	for _, tc := range []struct {
		name      string
		system    *Glicko
		player    Skill
		games     []Game
		wantError error
	}{
		{"NaN player rating", Default(), Skill{Rating: math.NaN(), Deviation: 200}, []Game{win}, rating.ErrInvalidSkill},
		{
			"NaN opponent rating",
			Default(),
			valid,
			[]Game{{Opponent: Skill{Rating: math.NaN(), Deviation: 350}, Outcome: rating.Win}},
			rating.ErrInvalidSkill,
		},
		{"infinite player deviation", Default(), Skill{Rating: 1500, Deviation: math.Inf(1)}, []Game{win}, rating.ErrInvalidSkill},
		{"zero player deviation", Default(), Skill{Rating: 1500, Deviation: 0}, []Game{win}, rating.ErrInvalidSkill},
		{
			"unknown outcome value",
			Default(),
			valid,
			[]Game{{Opponent: newcomer, Outcome: rating.Outcome(9)}},
			rating.ErrUnsupported,
		},
		{"zero value", new(Glicko), valid, []Game{win}, ErrInvalidOption},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rejectPeriod(t, tc.system, tc.player, tc.games, tc.wantError)
		})
	}
}

// rejectPeriod asserts RatePeriod refuses the given inputs with wantError and
// leaves the player's skill at the zero value.
func rejectPeriod(t *testing.T, system *Glicko, player Skill, games []Game, wantError error) {
	t.Helper()

	skill, err := system.RatePeriod(player, games...)
	if !errors.Is(err, wantError) {
		t.Errorf("RatePeriod error = %v, want %v", err, wantError)
	}

	if skill != (Skill{}) {
		t.Errorf("skill = %v, want the zero value", skill)
	}
}

func TestRatePeriod_NoGames(t *testing.T) {
	t.Parallel()

	system := Default()
	player := Skill{Rating: 1500, Deviation: 200}

	gameless, err := system.RatePeriod(player)
	if err != nil {
		t.Fatalf("gameless RatePeriod error = %v", err)
	}

	idle, err := system.Idle(player, 1)
	if err != nil {
		t.Fatalf("Idle error = %v", err)
	}

	if gameless != idle {
		t.Errorf("gameless period = %v, want Idle's %v exactly", gameless, idle)
	}
}

func TestRatePeriod_DeviationFloor(t *testing.T) {
	t.Parallel()

	// A period constant near zero keeps the deviation of 1 alive until the
	// game shrinks it; Default's c would grow it to 63 in step 1b and hide
	// the floor. The game alone would leave 29.95, so the period must end at
	// the code's enforced minimum of 30, the paper's recommended floor.
	system, err := New(C(1e-6))
	if err != nil {
		t.Fatalf("New error = %v", err)
	}

	newcomer := system.Newcomer()
	game := Game{Opponent: newcomer, Outcome: rating.Win}

	after := ratePeriod(t, system, Skill{Rating: 1500, Deviation: 1}, game)
	if after.Deviation != minDeviation {
		t.Errorf(
			"deviation = %v, want the enforced floor minDeviation = %v (the paper's recommended 30) exactly",
			after.Deviation,
			minDeviation,
		)
	}
}
