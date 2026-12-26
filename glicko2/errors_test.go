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
		errcontract.Rejection("glicko2.no_convergence", glicko2.ErrNoConvergence),
	}
}

// paths lists every error path of the package, the options first.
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
			Name:     "zero value",
			Sentinel: glicko2.ErrInvalidOption,
			Trigger: func() error {
				player := glicko2.Skill{Rating: 1500, Deviation: 350, Volatility: 0.06}
				_, err := new(glicko2.Glicko2).Idle(player, 1)

				return err
			},
			Message: "the system is the zero value, build it with New or Default",
		},
		{
			Name:     "NaN rating of the player",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				system := glicko2.Default()
				player := glicko2.Skill{Rating: math.NaN(), Deviation: 350, Volatility: 0.06}
				_, err := system.RatePeriod(player, glicko2.Game{Opponent: system.Newcomer(), Outcome: rating.Win})

				return err
			},
			Message: "the player: rating is NaN, deviation is 350 and volatility is 0.06, they must be finite",
		},
		{
			Name:     "zero deviation of an opponent",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				system := glicko2.Default()
				opponent := glicko2.Skill{Rating: 1500, Deviation: 0, Volatility: 0.06}
				_, err := system.RatePeriod(system.Newcomer(), glicko2.Game{Opponent: opponent, Outcome: rating.Win})

				return err
			},
			Message: "opponent 0: deviation is 0 and volatility is 0.06, they must be positive",
		},
		{
			Name:     "unknown outcome",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				system := glicko2.Default()
				game := glicko2.Game{Opponent: system.Newcomer(), Outcome: rating.Outcome(3)}
				_, err := system.RatePeriod(system.Newcomer(), game)

				return err
			},
			Message: "game 0: outcome is 3, it must be Win, Draw or Loss",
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
				_, err = system.RatePeriod(skill, glicko2.Game{Opponent: skill, Outcome: rating.Loss})

				return err
			},
			Message: "after 100 iterations the bracket is still wider than 1e-06",
		},
		{
			Name:     "a period without a finite result",
			Sentinel: glicko2.ErrNoConvergence,
			Trigger: func() error {
				system := glicko2.Default()
				player := glicko2.Skill{Rating: 1500, Deviation: 350, Volatility: 1e155}
				opponent := glicko2.Skill{Rating: 135000, Deviation: 131.25, Volatility: 0.02}
				_, err := system.RatePeriod(player, glicko2.Game{Opponent: opponent, Outcome: rating.Win})

				return err
			},
			Message: "the rating is +Inf, the deviation is 2.086873833145476e+156 and the volatility is 9.999999999999973e+154, " +
				"the rating must be finite and the deviation and the volatility positive and finite",
		},
	}
}
