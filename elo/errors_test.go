package elo_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "elo", sentinels()...)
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
		errcontract.Rejection("elo.invalid_option", elo.ErrInvalidOption),
		errcontract.Rejection("elo.overflow", elo.ErrOverflow),
	}
}

// tooManyBands builds one band more than a schedule can hold, all of them
// valid, so only the count is wrong.
func tooManyBands() []elo.Band {
	bands := make([]elo.Band, 9)
	for i := range bands {
		bands[i] = elo.Band{From: float64(i) * 100, K: 10}
	}

	return bands
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "zero K",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.K(0))

				return err
			},
			Message: "k is 0, it must be finite and positive",
		},
		{
			Name:     "NaN initial rating",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Initial(math.NaN()))

				return err
			},
			Message: "initial rating is NaN, it must be finite",
		},
		{
			Name:     "infinite home advantage",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.HomeAdvantage(math.Inf(1)))

				return err
			},
			Message: "home advantage is +Inf, it must be finite",
		},
		{
			Name:     "NaN floor",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Floor(math.NaN()))

				return err
			},
			Message: "floor is NaN, it must be finite, so give a finite floor below the initial rating 1500",
		},
		{
			Name:     "floor at the initial rating",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Floor(1500))

				return err
			},
			Message: "floor is 1500, it must be below the initial rating 1500, so lower the floor or raise the initial rating",
		},
		{
			Name:     "NaN band K",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Schedule(elo.Band{From: 2400, K: math.NaN()}))

				return err
			},
			Message: "band 0 has K NaN, it must be finite and positive, so give every band a positive K factor",
		},
		{
			Name:     "NaN band lower bound",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Schedule(elo.Band{From: math.NaN(), K: 10}))

				return err
			},
			Message: "band 0 has From NaN, it must be finite, so give every band a finite lower bound",
		},
		{
			Name:     "band below the band before it",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Schedule(elo.Band{From: 2400, K: 10}, elo.Band{From: 1600, K: 20}))

				return err
			},
			Message: "band 1 has From 1600, it must be greater than band 0's From 2400, so list the bands by From from the lowest upward",
		},
		{
			Name:     "too many bands",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, err := elo.New(elo.Schedule(tooManyBands()...))

				return err
			},
			Message: "the schedule has 9 bands, at most 8 fit, so pass at most 8 bands",
		},
		{
			Name:     "unknown outcome",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				system := elo.Default()
				_, _, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Outcome(3))

				return err
			},
			Message: "outcome is 3, it must be Win, Draw or Loss",
		},
		{
			Name:     "no sides",
			Sentinel: rating.ErrTooFewSides,
			Trigger: func() error {
				_, err := elo.Default().Rate(nil, rating.Match{})

				return err
			},
			Message: "the match has 0 sides, it needs at least two",
		},
		{
			Name:     "zero value",
			Sentinel: elo.ErrInvalidOption,
			Trigger: func() error {
				_, _, err := new(elo.Elo).Duel(elo.Skill{Rating: 1500}, elo.Skill{Rating: 1400}, rating.Win)

				return err
			},
			Message: "the system is the zero value, build it with New or Default",
		},
		{
			Name:     "NaN rating",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				_, err := elo.Default().ExpectedScore([]elo.Skill{{Rating: math.NaN()}, {Rating: 1500}})

				return err
			},
			Message: "side 0: rating is NaN, it must be finite",
		},
		{
			Name:     "overflow",
			Sentinel: elo.ErrOverflow,
			Trigger: func() error {
				system, err := elo.New(elo.K(1e308))
				if err != nil {
					return err
				}

				_, _, err = system.Duel(elo.Skill{Rating: 1.7e308}, elo.Skill{Rating: math.MaxFloat64}, rating.Win)

				return err
			},
			Message: "side 0 came out as rating +Inf, but a rating must be finite",
		},
	}
}
