// This file tests the rating period of the original Glicko system: the rejections of RatePeriod, a period without games, and the floor of the rating deviation.

package glicko

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

func TestRatePeriod_Rejects(t *testing.T) {
	t.Parallel()

	system := Default()
	valid := Skill{Rating: 1500, Deviation: 200}
	newcomer := Skill{Rating: 1500, Deviation: 350}

	win := []rating.Outcome{rating.Win}
	for _, tc := range []struct {
		name      string
		player    Skill
		opponents []Skill
		outcomes  []rating.Outcome
		wantErr   error
	}{
		{"outcome count differs", valid, []Skill{newcomer}, []rating.Outcome{rating.Win, rating.Loss}, ErrMismatchedResult},
		{"NaN player rating", Skill{Rating: math.NaN(), Deviation: 200}, []Skill{newcomer}, win, rating.ErrNonFiniteSkill},
		{"NaN opponent rating", valid, []Skill{{Rating: math.NaN(), Deviation: 350}}, win, rating.ErrNonFiniteSkill},
		{"infinite player deviation", Skill{Rating: 1500, Deviation: math.Inf(1)}, []Skill{newcomer}, win, rating.ErrNonFiniteSkill},
		{"zero player deviation", Skill{Rating: 1500, Deviation: 0}, []Skill{newcomer}, win, ErrInvalidOption},
		{"unknown outcome value", valid, []Skill{newcomer}, []rating.Outcome{9}, rating.ErrUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rejectPeriod(t, system, tc.player, tc.opponents, tc.outcomes, tc.wantErr)
		})
	}
}

// rejectPeriod asserts RatePeriod refuses the given inputs with wantErr and
// leaves the player's skill at the zero value.
func rejectPeriod(
	t *testing.T,
	system *Glicko,
	player Skill,
	opponents []Skill,
	outcomes []rating.Outcome,
	wantErr error,
) {
	t.Helper()

	skill, err := system.RatePeriod(player, opponents, outcomes)
	if !errors.Is(err, wantErr) {
		t.Errorf("RatePeriod error = %v, want %v", err, wantErr)
	}

	if skill != (Skill{}) {
		t.Errorf("skill = %v, want the zero value", skill)
	}
}

func TestRatePeriod_NoGames(t *testing.T) {
	t.Parallel()

	system := Default()
	player := Skill{Rating: 1500, Deviation: 200}

	gameless, err := system.RatePeriod(player, nil, nil)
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

	newcomer := Skill{Rating: 1500, Deviation: 350}

	after := ratePeriod(t, system, Skill{Rating: 1500, Deviation: 1}, []Skill{newcomer}, []rating.Outcome{rating.Win})
	if after.Deviation != minDeviation {
		t.Errorf(
			"deviation = %v, want the enforced floor minDeviation = %v (the paper's recommended 30) exactly",
			after.Deviation,
			minDeviation,
		)
	}
}
