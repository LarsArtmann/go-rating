package fit

import (
	"errors"
	"math"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// errOption is the error a rejecting test option returns.
var errOption = errors.New("rejected by the test option")

// errInvalid stands in for a batch model's ErrInvalidOption; the fit only adds
// what is wrong to an error that carries a code.
var errInvalid error = errorfamily.NewRejection("test.invalid", "invalid option")

// rejecting is an option that reports errOption.
func rejecting(*Settings) error {
	return errOption
}

// TestDefault checks the settings a fit starts from.
func TestDefault(t *testing.T) {
	t.Parallel()

	if got := Default(); got != (Settings{Tolerance: DefaultTolerance, MaxIterations: DefaultMaxIterations}) {
		t.Errorf("Default() = %+v, want tolerance %v and %d updates", got, DefaultTolerance, DefaultMaxIterations)
	}
}

// TestOptions checks that the two options set their setting and nothing else.
func TestOptions(t *testing.T) {
	t.Parallel()

	settings, err := Configure([]func(*Settings) error{Tolerance(1e-4), MaxIterations(7)}, errInvalid)
	if err != nil {
		t.Fatalf("Configure: %v", err)
	}

	want := Settings{Tolerance: 1e-4, MaxIterations: 7}
	if settings != want {
		t.Errorf("Configure = %+v, want %+v", settings, want)
	}
}

// TestConfigure_Rejected checks that the error of an option passes through
// unchanged, ahead of any validation.
func TestConfigure_Rejected(t *testing.T) {
	t.Parallel()

	_, err := Configure([]func(*Settings) error{Tolerance(0), rejecting}, errInvalid)
	if !errors.Is(err, errOption) {
		t.Errorf("Configure with a rejecting option = %v, want the option's error", err)
	}
}

// TestConfigure_Invalid checks that an unusable setting is rejected with an
// error that wraps the given sentinel and names the value.
func TestConfigure_Invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		options []func(*Settings) error
		want    string
	}{
		{"zero tolerance", []func(*Settings) error{Tolerance(0)}, "tolerance is 0"},
		{"tolerance of one", []func(*Settings) error{Tolerance(1)}, "tolerance is 1"},
		{"not a number", []func(*Settings) error{Tolerance(math.NaN())}, "tolerance is NaN"},
		{"infinite tolerance", []func(*Settings) error{Tolerance(math.Inf(1))}, "tolerance is +Inf"},
		{"no update", []func(*Settings) error{MaxIterations(0)}, "iteration limit is 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := Configure(tt.options, errInvalid)
			if !errors.Is(err, errInvalid) {
				t.Fatalf("Configure = %v, want an error wrapping the sentinel", err)
			}

			if got := err.Error(); !strings.Contains(got, tt.want) {
				t.Errorf("Configure = %q, want it to name %q", got, tt.want)
			}
		})
	}
}

// TestConfigure_NilOption checks that a nil option is rejected with an error
// that wraps the sentinel, names its position and returns the zero settings.
func TestConfigure_NilOption(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		options []func(*Settings) error
		want    string
	}{
		{
			"a nil option alone",
			[]func(*Settings) error{nil},
			"option 1 is nil, it must be one of the option functions of the package",
		},
		{
			"nil after a valid option",
			[]func(*Settings) error{Tolerance(0.5), nil},
			"option 2 is nil, it must be one of the option functions of the package",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings, err := Configure(tt.options, errInvalid)
			if !errors.Is(err, errInvalid) {
				t.Fatalf("Configure = %v, want an error wrapping the sentinel", err)
			}

			if got := err.Error(); !strings.HasSuffix(got, tt.want) {
				t.Errorf("Configure = %q, want it to end with %q", got, tt.want)
			}

			if settings != (Settings{}) {
				t.Errorf("Configure left the settings %+v, want the zero settings", settings)
			}
		})
	}
}

// TestNoConvergence checks the error of a fit that ran out of updates.
func TestNoConvergence(t *testing.T) {
	t.Parallel()

	err := Settings{Tolerance: 0.5, MaxIterations: 3}.NoConvergence(errInvalid)
	if !errors.Is(err, errInvalid) ||
		!strings.Contains(err.Error(), "the fit ran 3 updates") ||
		!strings.Contains(err.Error(), "still above the tolerance 0.5") ||
		!strings.Contains(err.Error(), "but the change must end at or below it") {
		t.Errorf("NoConvergence = %v, want the sentinel and the settings named", err)
	}
}

// TestIterate_Converges checks that the iteration starts every worth at
// StartWorth and stops on a settled step, reporting convergence.
func TestIterate_Converges(t *testing.T) {
	t.Parallel()

	const competitors = 4

	calls := 0
	settled := func(worths []float64) float64 {
		calls++

		for i := range worths {
			if worths[i] != StartWorth {
				t.Errorf("step %d: worth %d = %v, want %v", calls, i, worths[i], StartWorth)
			}
		}

		if calls == 3 {
			return 0
		}

		return 1
	}

	worths, converged := Default().Iterate(competitors, settled)
	if !converged || len(worths) != competitors || calls != 3 {
		t.Errorf("Iterate = %v worths after %d steps, settled %v; want %d worths after 3 steps, settled",
			len(worths), calls, converged, competitors)
	}
}

// TestIterate_NeverSettles checks that an unsettled step runs out of updates
// without reporting convergence.
func TestIterate_NeverSettles(t *testing.T) {
	t.Parallel()

	const competitors = 4

	settings := Settings{Tolerance: 0.5, MaxIterations: 5}

	_, converged := settings.Iterate(competitors, func([]float64) float64 { return 1 })
	if converged {
		t.Error("Iterate with a step that never settles reports convergence")
	}
}

// TestSettle checks that the new worths are copied and the largest relative
// change is returned.
func TestSettle(t *testing.T) {
	t.Parallel()

	worths := []float64{1, 10}

	if change := Settle([]float64{1.5, 11}, worths); math.Abs(change-0.5) > 1e-15 {
		t.Errorf("Settle = %v, want 0.5", change)
	}

	if worths[0] != 1.5 || worths[1] != 11 {
		t.Errorf("Settle left %v, want [1.5 11]", worths)
	}
}

// TestAbilities checks the centred logarithms of the worths.
func TestAbilities(t *testing.T) {
	t.Parallel()

	got := Abilities([]float64{1, math.E, 1 / math.E})
	for i, want := range []float64{0, 1, -1} {
		if math.Abs(got[i]-want) > 1e-15 {
			t.Errorf("Abilities[%d] = %v, want %v", i, got[i], want)
		}
	}
}

// TestInOrder checks that the skills come back in the competitors' order and
// that a missing skill is rejected with the given sentinel.
func TestInOrder(t *testing.T) {
	t.Parallel()

	skills := map[string]abilitySkill{"a": 1, "b": 2}

	got, err := InOrder([]string{"b", "a"}, skills, errInvalid)
	if err != nil || got[0] != 2 || got[1] != 1 {
		t.Errorf("InOrder = %v, %v; want [2 1] and no error", got, err)
	}

	if _, err := InOrder([]string{"a", "c"}, skills, errInvalid); !errors.Is(err, errInvalid) {
		t.Errorf("InOrder with a missing skill = %v, want the sentinel", err)
	}
}

// TestBy checks that every competitor is mapped to the skill of its ability.
func TestBy(t *testing.T) {
	t.Parallel()

	got := By([]string{"a", "b"}, []float64{1, -1}, func(a float64) abilitySkill { return abilitySkill(a) })
	if len(got) != 2 || got["a"] != 1 || got["b"] != -1 {
		t.Errorf("By = %v, want a: 1 and b: -1", got)
	}
}

// TestPositions checks the position of every item in the order given.
func TestPositions(t *testing.T) {
	t.Parallel()

	got := Positions([]string{"b", "a"})
	if len(got) != 2 || got["b"] != 0 || got["a"] != 1 {
		t.Errorf("Positions = %v, want b: 0 and a: 1", got)
	}
}

// abilitySkill is a skill whose score is its ability.
type abilitySkill float64

// Score returns the ability.
func (a abilitySkill) Score() float64 {
	return float64(a)
}
