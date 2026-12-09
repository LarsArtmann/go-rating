package glicko_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/glicko"
	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "glicko", sentinels()...)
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
		errcontract.Rejection("glicko.invalid_option", glicko.ErrInvalidOption),
		errcontract.Rejection("glicko.mismatched_result", glicko.ErrMismatchedResult),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko.New(glicko.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "zero c",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko.New(glicko.C(0))

				return err
			},
			Message: "c is 0, it must be finite and positive",
		},
		{
			Name:     "NaN initial rating",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko.New(glicko.Initial(math.NaN(), 350))

				return err
			},
			Message: "initial rating is NaN, it must be finite",
		},
		{
			Name:     "zero initial deviation",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko.New(glicko.Initial(1500, 0))

				return err
			},
			Message: "initial deviation is 0, it must be finite and positive",
		},
		{
			Name:     "NaN rating of the player",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				system := glicko.Default()
				player := glicko.Skill{Rating: math.NaN(), Deviation: 350}
				_, err := system.RatePeriod(player, []glicko.Skill{system.Newcomer()}, []rating.Outcome{rating.Win})

				return err
			},
			Message: "the player: rating is NaN and deviation is 350, they must be finite",
		},
		{
			Name:     "zero deviation of the player",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				system := glicko.Default()
				player := glicko.Skill{Rating: 1500, Deviation: 0}
				_, err := system.RatePeriod(player, []glicko.Skill{system.Newcomer()}, []rating.Outcome{rating.Win})

				return err
			},
			Message: "the player: deviation is 0, it must be positive",
		},
		{
			Name:     "outcome count",
			Sentinel: glicko.ErrMismatchedResult,
			Trigger: func() error {
				system := glicko.Default()
				_, err := system.RatePeriod(system.Newcomer(), []glicko.Skill{system.Newcomer()}, nil)

				return err
			},
			Message: "the period lists 1 opponent but 0 outcomes, and every opponent needs an outcome",
		},
		{
			Name:     "NaN rating of an opponent",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				system := glicko.Default()
				opponent := glicko.Skill{Rating: math.NaN(), Deviation: 350}
				_, err := system.RatePeriod(system.Newcomer(), []glicko.Skill{opponent}, []rating.Outcome{rating.Win})

				return err
			},
			Message: "opponent 0: rating is NaN and deviation is 350, they must be finite",
		},
		{
			Name:     "unknown outcome",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				system := glicko.Default()
				outcomes := []rating.Outcome{rating.Outcome(3)}
				_, err := system.RatePeriod(system.Newcomer(), []glicko.Skill{system.Newcomer()}, outcomes)

				return err
			},
			Message: "outcome 0 is 3, it must be Win, Draw or Loss",
		},
		{
			Name:     "negative periods",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				_, err := glicko.Default().Idle(glicko.Default().Newcomer(), -1)

				return err
			},
			Message: "periods is -1, it must not be negative",
		},
		{
			Name:     "NaN rating of an idle player",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				player := glicko.Skill{Rating: math.NaN(), Deviation: 350}
				_, err := glicko.Default().Idle(player, 1)

				return err
			},
			Message: "the player: rating is NaN and deviation is 350, they must be finite",
		},
		{
			Name:     "one side",
			Sentinel: rating.ErrTooFewSides,
			Trigger: func() error {
				skills := []glicko.Skill{{Rating: 1500, Deviation: 350}}
				_, err := glicko.Default().Rate(skills, rating.Match{})

				return err
			},
			Message: "the match has 1 side, it needs at least two",
		},
		{
			Name:     "NaN rating of a side",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				skills := []glicko.Skill{{Rating: math.NaN(), Deviation: 350}, {Rating: 1500, Deviation: 350}}
				_, err := glicko.Default().Rate(skills, rating.Match{})

				return err
			},
			Message: "side 0: rating is NaN and deviation is 350, they must be finite",
		},
		{
			Name:     "zero deviation of a side",
			Sentinel: glicko.ErrInvalidOption,
			Trigger: func() error {
				skills := []glicko.Skill{{Rating: 1500, Deviation: 0}, {Rating: 1500, Deviation: 350}}
				_, err := glicko.Default().Rate(skills, rating.Match{})

				return err
			},
			Message: "side 0: deviation is 0, it must be positive",
		},
		{
			Name:     "NaN rating in a duel",
			Sentinel: rating.ErrNonFiniteSkill,
			Trigger: func() error {
				player := glicko.Skill{Rating: math.NaN(), Deviation: 350}
				_, _, err := glicko.Default().Duel(player, glicko.Default().Newcomer(), rating.Win)

				return err
			},
			Message: "side 0: rating is NaN and deviation is 350, they must be finite",
		},
	}
}
