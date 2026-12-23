package trueskill_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "trueskill", sentinels()...)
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
		errcontract.Rejection("trueskill.invalid_option", trueskill.ErrInvalidOption),
		errcontract.Rejection("trueskill.floating_point", trueskill.ErrFloatingPoint),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "zero value",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := new(trueskill.TrueSkill).RateTeams(nil, rating.Match{})

				return err
			},
			Message: "the system is the zero value, build it with New or Default",
		},
		{
			Name:     "nil pointer",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := (*trueskill.TrueSkill)(nil).RateTeams(nil, rating.Match{})

				return err
			},
			Message: "the system is the zero value, build it with New or Default",
		},
		{
			Name:     "one competitor",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				_, err := trueskill.Default().ExpectedScore([]trueskill.Skill{{Mu: 0, Sigma: 1}})

				return err
			},
			Message: "the expected score is for 2 competitors, but the match has 1 competitor",
		},
		{
			Name:     "NaN mean",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				skills := []trueskill.Skill{{Mu: math.NaN(), Sigma: 1}, {Mu: 0, Sigma: 1}}
				_, err := trueskill.Default().ExpectedScore(skills)

				return err
			},
			Message: "competitor 0 has mean NaN and deviation 1, they must be finite",
		},
		{
			Name:     "negative deviation in the expected score",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				skills := []trueskill.Skill{{Mu: 25, Sigma: -1}, trueskill.Default().Newcomer()}
				_, err := trueskill.Default().ExpectedScore(skills)

				return err
			},
			Message: "competitor 0 has deviation -1, it must be finite and positive",
		},
		{
			Name:     "one team",
			Sentinel: rating.ErrTooFewSides,
			Trigger: func() error {
				_, err := trueskill.Default().RateTeams([][]trueskill.Skill{{{Mu: 0, Sigma: 1}}}, rating.Match{})

				return err
			},
			Message: "the match has 1 team, it needs at least two",
		},
		{
			Name:     "empty team",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				_, err := trueskill.Default().RateTeams([][]trueskill.Skill{{}, {{Mu: 0, Sigma: 1}}}, rating.Match{})

				return err
			},
			Message: "team 0 is empty, but every team needs a member",
		},
		{
			Name:     "NaN skill",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				teams := [][]trueskill.Skill{{{Mu: math.NaN(), Sigma: 1}}, {{Mu: 0, Sigma: 1}}}
				_, err := trueskill.Default().RateTeams(teams, rating.Match{})

				return err
			},
			Message: "member 0 of team 0 has mean NaN and deviation 1, they must be finite",
		},
		{
			Name:     "zero deviation",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				teams := [][]trueskill.Skill{{{Mu: 0, Sigma: 0}}, {{Mu: 0, Sigma: 1}}}
				_, err := trueskill.Default().RateTeams(teams, rating.Match{})

				return err
			},
			Message: "member 0 of team 0 has deviation 0, it must be finite and positive",
		},
		{
			Name:     "weight above one",
			Sentinel: rating.ErrInvalidWeight,
			Trigger: func() error {
				teams := [][]trueskill.Skill{{{Mu: 0, Sigma: 1}}, {{Mu: 0, Sigma: 1}}}
				_, err := trueskill.Default().RateTeams(teams, rating.Match{Weights: [][]float64{{2}, {1}}})

				return err
			},
			Message: "member 0 of team 0 has weight 2, it must not exceed 1",
		},
		{
			Name:     "NaN mu",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.Mu(math.NaN()))

				return err
			},
			Message: "mu is NaN, it must be finite",
		},
		{
			Name:     "zero sigma",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.Sigma(0))

				return err
			},
			Message: "sigma is 0, it must be finite and positive",
		},
		{
			Name:     "negative beta",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.Beta(-1))

				return err
			},
			Message: "beta is -1, it must be finite and positive",
		},
		{
			Name:     "negative tau",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.Tau(-1))

				return err
			},
			Message: "tau is -1, it must be finite and non-negative",
		},
		{
			Name:     "draw probability of one",
			Sentinel: trueskill.ErrInvalidOption,
			Trigger: func() error {
				_, err := trueskill.New(trueskill.DrawProbability(1))

				return err
			},
			Message: "draw probability is 1, it must be at least 0 and below 1",
		},
		{
			Name:     "decided match",
			Sentinel: trueskill.ErrFloatingPoint,
			Trigger: func() error {
				teams := [][]trueskill.Skill{{{Mu: 1e6, Sigma: 1}}, {{Mu: 0, Sigma: 1}}}
				_, err := trueskill.Default().RateTeams(teams, rating.Match{})

				return err
			},
			Message: "the result between the teams in rank positions 0 and 1: the match removes a variance fraction of 0, but a fraction must be between 0 and 1 (standardized difference 1.65e+05, standardized draw margin 0.122)",
		},
		{
			Name:     "tie",
			Sentinel: trueskill.ErrFloatingPoint,
			Trigger: func() error {
				teams := [][]trueskill.Skill{{{Mu: 1e6, Sigma: 1}}, {{Mu: 0, Sigma: 1}}}
				_, err := trueskill.Default().RateTeams(teams, rating.Match{Ranks: []int{0, 0}})

				return err
			},
			Message: "the result between the teams in rank positions 0 and 1: the draw interval has denominator 0 for standardized difference 1.65e+05 and standardized draw margin 0.122, but a denominator must not be 0",
		},
		{
			Name:     "draw margin not finite",
			Sentinel: trueskill.ErrFloatingPoint,
			Trigger: func() error {
				system, err := trueskill.New(trueskill.DrawProbability(0.9999999999999999))
				if err != nil {
					return err
				}

				teams := [][]trueskill.Skill{{system.Newcomer()}, {system.Newcomer()}}

				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "the result between the teams in rank positions 0 and 1: " +
				"the draw margin of the match is not finite for sigma 13.176683953104439",
		},
		{
			Name:     "standardized difference not finite",
			Sentinel: trueskill.ErrFloatingPoint,
			Trigger: func() error {
				system, err := trueskill.New(trueskill.Sigma(1.3e154))
				if err != nil {
					return err
				}

				teams := [][]trueskill.Skill{{system.Newcomer()}, {system.Newcomer()}}

				_, err = system.RateTeams(teams, rating.Match{})

				return err
			},
			Message: "the result between the teams in rank positions 0 and 1: " +
				"the standardized difference of the match is not finite for sigma +Inf",
		},
	}
}
