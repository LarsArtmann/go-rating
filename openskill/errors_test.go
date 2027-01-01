package openskill_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "openskill", sentinels()...)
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
		errcontract.Rejection("openskill.invalid_option", openskill.ErrInvalidOption),
		errcontract.Rejection("openskill.overflow", openskill.ErrOverflow),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "zero value",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := new(openskill.OpenSkill).RateTeams(nil, rating.Match{})

				return err
			},
			Message: "the system is the zero value, build it with New or Default",
		},
		{
			Name:     "unknown model",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				_, err := openskill.New(openskill.Model(5))

				return err
			},
			Message: "model is 5, it must be one of the five Model constants",
		},
		{
			Name:     "NaN mu",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Mu(math.NaN()))

				return err
			},
			Message: "mu is NaN, it must be finite",
		},
		{
			Name:     "zero sigma",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Sigma(0))

				return err
			},
			Message: "sigma is 0, it must be positive",
		},
		{
			Name:     "negative tau",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Tau(-1))

				return err
			},
			Message: "tau is -1, it must not be negative",
		},
		{
			Name:     "kappa of one",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Kappa(1))

				return err
			},
			Message: "kappa is 1, it must be below 1",
		},
		{
			Name:     "two settings",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Sigma(0), openskill.Kappa(1))

				return err
			},
			Message: "sigma is 0, it must be positive; kappa is 1, it must be below 1",
		},
		{
			Name:     "NaN epsilon",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.ThurstoneMostellerFull, openskill.Epsilon(math.NaN()))

				return err
			},
			Message: "epsilon is NaN, it must be finite",
		},
		{
			Name:     "infinite epsilon",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.ThurstoneMostellerFull, openskill.Epsilon(math.Inf(1)))

				return err
			},
			Message: "epsilon is +Inf, it must be finite",
		},
		{
			Name:     "negative epsilon",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.ThurstoneMostellerPartial, openskill.Epsilon(-0.1))

				return err
			},
			Message: "epsilon is -0.1, it must not be negative",
		},
		{
			Name:     "zero window",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.BradleyTerryPartial, openskill.PairingWindow(0))

				return err
			},
			Message: "window is 0, it must be at least 1",
		},
		{
			Name:     "negative window",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.BradleyTerryPartial, openskill.PairingWindow(-1))

				return err
			},
			Message: "window is -1, it must be at least 1",
		},
		{
			Name:     "epsilon on a model that never reads it",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.PlackettLuce, openskill.Epsilon(0.1))

				return err
			},
			Message: "the model never reads the draw margin, so the option would change no " +
				"result, build the system with ThurstoneMostellerFull or ThurstoneMostellerPartial",
		},
		{
			Name:     "window on a model that never reads it",
			Sentinel: openskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := openskill.New(openskill.ThurstoneMostellerFull, openskill.PairingWindow(1))

				return err
			},
			Message: "the model never reads the pairing window, so the option would change " +
				"no result, build the system with BradleyTerryPartial or ThurstoneMostellerPartial",
		},
		{
			Name:     "NaN skill",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				system, err := openskill.New(openskill.PlackettLuce)
				if err != nil {
					return err
				}

				teams := [][]openskill.Skill{
					{{Mu: math.NaN(), Sigma: 25.0 / 3}},
					{{Mu: 25, Sigma: 25.0 / 3}},
				}
				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "team 0 member 0: mu is NaN and sigma is 8.333333333333334, they must be finite",
		},
		{
			Name:     "zero sigma of a skill",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				system, err := openskill.New(openskill.PlackettLuce)
				if err != nil {
					return err
				}

				teams := [][]openskill.Skill{
					{{Mu: 25}},
					{{Mu: 25, Sigma: 25.0 / 3}},
				}
				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "team 0 member 0: sigma is 0, it must be positive",
		},
		{
			Name:     "empty team",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				system, err := openskill.New(openskill.PlackettLuce)
				if err != nil {
					return err
				}

				teams := [][]openskill.Skill{
					{},
					{{Mu: 25, Sigma: 25.0 / 3}},
				}
				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "team 0 is empty, but every team needs a member",
		},
		{
			Name:     "overflow",
			Sentinel: openskill.ErrOverflow,
			Trigger: func() error {
				system, err := openskill.New(openskill.PlackettLuce)
				if err != nil {
					return err
				}

				teams := [][]openskill.Skill{
					{{Mu: 0, Sigma: 1e-300}},
					{{Mu: 0, Sigma: 1e200}},
				}
				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "team 1 member 0 came out as mu NaN and sigma NaN, " +
				"but mu must be finite and sigma finite and positive",
		},
	}
}
