package glicko2_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "glicko2", sentinels()...)
}

// TestMessages pins, for every error path of the package, the sentinel the
// error matches and the exact text a caller sees after the code.
func TestMessages(t *testing.T) {
	t.Parallel()

	errcontract.AssertPaths(t, sentinels(), paths()...)
}

// sentinels lists every sentinel of the package with its code and family.
func sentinels() []errcontract.Sentinel {
	return []errcontract.Sentinel{
		errcontract.Rejection("glicko2.invalid_option", glicko2.ErrInvalidOption),
		errcontract.Rejection("glicko2.mismatched_result", glicko2.ErrMismatchedResult),
		errcontract.Rejection("glicko2.no_convergence", glicko2.ErrNoConvergence),
	}
}

// paths lists every error path of the package, in the order of the source.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko2.New(glicko2.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "tau out of range",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko2.New(glicko2.Tau(0))

				return err
			},
			Message: "tau is 0, it must be finite and in the range from 0.3 to 1.2",
		},
		{
			Name:     "NaN initial rating",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko2.New(glicko2.Initial(math.NaN(), 350, 0.06))

				return err
			},
			Message: "the initial rating is NaN, the initial deviation is 350 and the initial volatility is 0.06, " +
				"they must be finite",
		},
		{
			Name:     "zero initial deviation",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko2.New(glicko2.Initial(1500, 0, 0.06))

				return err
			},
			Message: "the initial deviation is 0, it must be positive",
		},
		{
			Name:     "zero initial volatility",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko2.New(glicko2.Initial(1500, 350, 0))

				return err
			},
			Message: "the initial volatility is 0, it must be positive",
		},
		{
			Name:     "NaN rating of the player",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				system := glicko2.Default()
				player := glicko2.Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}
				_, err := system.RatePeriod(player, []glicko2.Skill{system.Newcomer()}, []rating.Outcome{rating.Win})

				return err
			},
			Message: "the player: rating is NaN, deviation is 350 and volatility is 0.06, they must be finite",
		},
		{
			Name:     "zero deviation of an opponent",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				system := glicko2.Default()
				opponent := glicko2.Skill{Rating: 1500, Deviation: 0, Volatility: 0.06}
				_, err := system.RatePeriod(system.Newcomer(), []glicko2.Skill{opponent}, []rating.Outcome{rating.Win})

				return err
			},
			Message: "opponent 0: deviation is 0 and volatility is 0.06, they must be positive",
		},
		{
			Name:     "outcome count",
			Sentinel: glicko2.ErrMismatchedResult,
			Trigger: func() error {
				system := glicko2.Default()
				_, err := system.RatePeriod(system.Newcomer(), []glicko2.Skill{system.Newcomer()}, nil)

				return err
			},
			Message: "the period lists 1 opponent but 0 outcomes, and every opponent needs an outcome",
		},
		{
			Name:     "no convergence",
			Sentinel: glicko2.ErrNoConvergence,
			Trigger: func() error {
				system, err := glicko2.New(glicko2.Tau(0.3))
				if err != nil {
					return err
				}

				skill := glicko2.Skill{Rating: 0, Deviation: 1e-10, Volatility: 1e-20}
				_, err = system.RatePeriod(skill, []glicko2.Skill{skill}, []rating.Outcome{rating.Loss})

				return err
			},
			Message: "after 100 iterations the bracket is still wider than 1e-06",
		},
	}
}
