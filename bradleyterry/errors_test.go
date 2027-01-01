package bradleyterry_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/bradleyterry"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "bradleyterry", sentinels()...)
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
		errcontract.Rejection("bradleyterry.invalid_option", bradleyterry.ErrInvalidOption),
		errcontract.Rejection("bradleyterry.self_comparison", bradleyterry.ErrSelfComparison),
		errcontract.Rejection("bradleyterry.invalid_key", bradleyterry.ErrInvalidKey),
		errcontract.Rejection("bradleyterry.no_games", bradleyterry.ErrNoGames),
		errcontract.Rejection("bradleyterry.disconnected", bradleyterry.ErrDisconnected),
		errcontract.Rejection("bradleyterry.missing_skill", bradleyterry.ErrMissingSkill),
		errcontract.Rejection("bradleyterry.no_finite_estimate", bradleyterry.ErrNoFiniteEstimate),
		errcontract.Rejection("bradleyterry.no_convergence", bradleyterry.ErrNoConvergence),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: bradleyterry.ErrInvalidOption,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				_, err := bradleyterry.Fit(data, bradleyterry.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "tolerance out of range",
			Sentinel: bradleyterry.ErrInvalidOption,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, err := bradleyterry.Fit(data, bradleyterry.Tolerance(2))

				return err
			},
			Message: "tolerance is 2, it must be finite and between 0 and 1",
		},
		{
			Name:     "iteration limit",
			Sentinel: bradleyterry.ErrInvalidOption,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, err := bradleyterry.Fit(data, bradleyterry.MaxIterations(0))

				return err
			},
			Message: "iteration limit is 0, it must be at least 1",
		},
		{
			Name:     "no convergence",
			Sentinel: bradleyterry.ErrNoConvergence,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, err := bradleyterry.Fit(data, bradleyterry.MaxIterations(1))

				return err
			},
			Message: "the fit ran 1 update and the largest relative change is still above the tolerance 1e-10, " +
				"but the change must end at or below it",
		},
		{
			Name:     "no games",
			Sentinel: bradleyterry.ErrNoGames,
			Trigger: func() error {
				_, err := bradleyterry.Fit(bradleyterry.NewDataset[string]())

				return err
			},
			Message: "no games to fit: the dataset holds 0 competitors and 0 comparisons, so there is nothing to estimate; record at least one comparison with Add first",
		},
		{
			Name:     "self comparison",
			Sentinel: bradleyterry.ErrSelfComparison,
			Trigger: func() error {
				return bradleyterry.NewDataset[string]().Add("a", "a")
			},
			Message: "a is compared with themselves, but a comparison needs two competitors",
		},
		{
			Name:     "invalid winner key",
			Sentinel: bradleyterry.ErrInvalidKey,
			Trigger: func() error {
				return bradleyterry.NewDataset[float64]().Add(math.NaN(), 1)
			},
			Message: "the winner NaN does not compare equal to itself, so the dataset can never find it again",
		},
		{
			Name:     "invalid loser key",
			Sentinel: bradleyterry.ErrInvalidKey,
			Trigger: func() error {
				return bradleyterry.NewDataset[float64]().Add(1, math.NaN())
			},
			Message: "the loser NaN does not compare equal to itself, so the dataset can never find it again",
		},
		{
			Name:     "disconnected",
			Sentinel: bradleyterry.ErrDisconnected,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("c", "d")
				_, err := bradleyterry.Fit(data)

				return err
			},
			Message: "the comparison graph over 4 competitors and 2 comparisons is not connected, so the abilities cannot all be estimated; record comparisons that connect every competitor to the others",
		},
		{
			Name:     "competitor that never wins",
			Sentinel: bradleyterry.ErrNoFiniteEstimate,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("x", "y")
				data.Add("y", "x")
				data.Add("x", "z")
				data.Add("y", "z")
				_, err := bradleyterry.Fit(data)

				return err
			},
			Message: "competitor z never wins, but every competitor needs at least one win and one loss",
		},
		{
			Name:     "competitor that never loses",
			Sentinel: bradleyterry.ErrNoFiniteEstimate,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("b", "c")
				data.Add("a", "c")
				_, err := bradleyterry.Fit(data)

				return err
			},
			Message: "competitor a never loses, but every competitor needs at least one win and one loss",
		},
		{
			Name:     "missing skill",
			Sentinel: bradleyterry.ErrMissingSkill,
			Trigger: func() error {
				data := bradleyterry.NewDataset[string]()
				data.Add("a", "b")
				data.Add("b", "a")
				data.Add("b", "c")
				data.Add("c", "b")
				_, err := bradleyterry.LogLikelihood(map[string]bradleyterry.Skill{"a": {Ability: 0}}, data)

				return err
			},
			Message: "competitor b has no skill, but every competitor of the dataset needs one",
		},
	}
}
