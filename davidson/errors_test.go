package davidson_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "davidson", sentinels()...)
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
		errcontract.Rejection("davidson.invalid_option", davidson.ErrInvalidOption),
		errcontract.Rejection("davidson.self_comparison", davidson.ErrSelfComparison),
		errcontract.Rejection("davidson.invalid_key", davidson.ErrInvalidKey),
		errcontract.Rejection("davidson.no_games", davidson.ErrNoGames),
		errcontract.Rejection("davidson.disconnected", davidson.ErrDisconnected),
		errcontract.Rejection("davidson.missing_skill", davidson.ErrMissingSkill),
		errcontract.Rejection("davidson.no_finite_estimate", davidson.ErrNoFiniteEstimate),
		errcontract.Rejection("davidson.no_convergence", davidson.ErrNoConvergence),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: davidson.ErrInvalidOption,
			Trigger: func() error {
				_, _, err := davidson.Fit(davidson.NewDataset[string](), davidson.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "tolerance out of range",
			Sentinel: davidson.ErrInvalidOption,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, _, err := davidson.Fit(data, davidson.Tolerance(2))

				return err
			},
			Message: "tolerance is 2, it must be finite and between 0 and 1",
		},
		{
			Name:     "iteration limit",
			Sentinel: davidson.ErrInvalidOption,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, _, err := davidson.Fit(data, davidson.MaxIterations(0))

				return err
			},
			Message: "iteration limit is 0, it must be at least 1",
		},
		{
			Name:     "no convergence",
			Sentinel: davidson.ErrNoConvergence,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("a", "b")
				data.Add("b", "a")
				_, _, err := davidson.Fit(data, davidson.MaxIterations(1))

				return err
			},
			Message: "the fit ran 1 update and the largest relative change is still above the tolerance 1e-10, but the change must end at or below it",
		},
		{
			Name:     "tie parameter",
			Sentinel: davidson.ErrInvalidOption,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("b", "c")
				data.Add("a", "c")
				_, err := davidson.LogLikelihood(map[string]davidson.Skill{
					"a": {}, "b": {}, "c": {},
				}, -1, data)

				return err
			},
			Message: "tie parameter is -1, it must be finite and not negative",
		},
		{
			Name:     "no games",
			Sentinel: davidson.ErrNoGames,
			Trigger: func() error {
				_, _, err := davidson.Fit(davidson.NewDataset[string]())

				return err
			},
			Message: "no games to fit: the dataset holds 0 competitors and 0 games, " +
				"so there is nothing to estimate; record at least one game with Add or AddTie first",
		},
		{
			Name:     "self comparison",
			Sentinel: davidson.ErrSelfComparison,
			Trigger: func() error {
				return davidson.NewDataset[string]().Add("a", "a")
			},
			Message: "a plays against themselves, but a game needs two competitors",
		},
		{
			Name:     "self tie",
			Sentinel: davidson.ErrSelfComparison,
			Trigger: func() error {
				return davidson.NewDataset[string]().AddTie("b", "b")
			},
			Message: "b ties with themselves, but a game needs two competitors",
		},
		{
			Name:     "invalid winner key",
			Sentinel: davidson.ErrInvalidKey,
			Trigger: func() error {
				return davidson.NewDataset[float64]().Add(math.NaN(), 1)
			},
			Message: "the winner NaN does not compare equal to itself, so the dataset can never find it again",
		},
		{
			Name:     "invalid loser key",
			Sentinel: davidson.ErrInvalidKey,
			Trigger: func() error {
				return davidson.NewDataset[float64]().Add(1, math.NaN())
			},
			Message: "the loser NaN does not compare equal to itself, so the dataset can never find it again",
		},
		{
			Name:     "invalid key of the first competitor of a tie",
			Sentinel: davidson.ErrInvalidKey,
			Trigger: func() error {
				return davidson.NewDataset[float64]().AddTie(math.NaN(), 1)
			},
			Message: "the first competitor of a tie NaN does not compare equal to itself, " +
				"so the dataset can never find it again",
		},
		{
			Name:     "invalid key of the second competitor of a tie",
			Sentinel: davidson.ErrInvalidKey,
			Trigger: func() error {
				return davidson.NewDataset[float64]().AddTie(1, math.NaN())
			},
			Message: "the second competitor of a tie NaN does not compare equal to itself, " +
				"so the dataset can never find it again",
		},
		{
			Name:     "disconnected",
			Sentinel: davidson.ErrDisconnected,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("c", "d")
				_, _, err := davidson.Fit(data)

				return err
			},
			Message: "the comparison graph over 4 competitors and 2 games (0 ties) is not connected, " +
				"so the abilities cannot all be estimated; record games that connect every competitor to the others",
		},
		{
			Name:     "competitor that never wins or ties",
			Sentinel: davidson.ErrNoFiniteEstimate,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("x", "y")
				data.Add("y", "x")
				data.Add("x", "z")
				data.Add("y", "z")
				_, _, err := davidson.Fit(data)

				return err
			},
			Message: "competitor z never wins or ties, but every competitor needs a win or tie and a loss or tie",
		},
		{
			Name:     "competitor that never loses or ties",
			Sentinel: davidson.ErrNoFiniteEstimate,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("b", "c")
				data.Add("a", "c")
				_, _, err := davidson.Fit(data)

				return err
			},
			Message: "competitor a never loses or ties, but every competitor needs a win or tie and a loss or tie",
		},
		{
			Name:     "missing skill",
			Sentinel: davidson.ErrMissingSkill,
			Trigger: func() error {
				data := davidson.NewDataset[string]()
				data.Add("a", "b")
				data.Add("b", "c")
				data.Add("a", "c")
				_, err := davidson.LogLikelihood(map[string]davidson.Skill{"a": {}}, 0, data)

				return err
			},
			Message: "competitor b has no skill, but every competitor of the dataset needs one",
		},
	}
}
