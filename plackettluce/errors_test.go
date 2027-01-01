package plackettluce_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/plackettluce"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "plackettluce", sentinels()...)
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
		errcontract.Rejection("plackettluce.invalid_option", plackettluce.ErrInvalidOption),
		errcontract.Rejection("plackettluce.invalid_ranking", plackettluce.ErrInvalidRanking),
		errcontract.Rejection("plackettluce.invalid_key", plackettluce.ErrInvalidKey),
		errcontract.Rejection("plackettluce.no_rankings", plackettluce.ErrNoRankings),
		errcontract.Rejection("plackettluce.never_first", plackettluce.ErrNeverFirst),
		errcontract.Rejection("plackettluce.missing_skill", plackettluce.ErrMissingSkill),
		errcontract.Rejection("plackettluce.no_finite_estimate", plackettluce.ErrNoFiniteEstimate),
		errcontract.Rejection("plackettluce.no_convergence", plackettluce.ErrNoConvergence),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: plackettluce.ErrInvalidOption,
			Trigger: func() error {
				_, err := plackettluce.Fit(plackettluce.NewDataset[string](), plackettluce.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "tolerance out of range",
			Sentinel: plackettluce.ErrInvalidOption,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b", "c"})
				data.AddRanking([]string{"b", "c", "a"})
				data.AddRanking([]string{"c", "a", "b"})
				_, err := plackettluce.Fit(data, plackettluce.Tolerance(2))

				return err
			},
			Message: "tolerance is 2, it must be finite and between 0 and 1",
		},
		{
			Name:     "iteration limit",
			Sentinel: plackettluce.ErrInvalidOption,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b", "c"})
				data.AddRanking([]string{"b", "c", "a"})
				data.AddRanking([]string{"c", "a", "b"})
				_, err := plackettluce.Fit(data, plackettluce.MaxIterations(0))

				return err
			},
			Message: "iteration limit is 0, it must be at least 1",
		},
		{
			Name:     "no convergence",
			Sentinel: plackettluce.ErrNoConvergence,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b", "c"})
				data.AddRanking([]string{"b", "c", "a"})
				data.AddRanking([]string{"c", "a", "b"})
				data.AddRanking([]string{"a", "b", "c"})
				_, err := plackettluce.Fit(data, plackettluce.MaxIterations(1))

				return err
			},
			Message: "the fit ran 1 update and the largest relative change is still above the tolerance 1e-10, " +
				"but the change must end at or below it",
		},
		{
			Name:     "nil dataset",
			Sentinel: plackettluce.ErrNoRankings,
			Trigger: func() error {
				var data *plackettluce.Dataset[string]

				_, err := plackettluce.Fit(data)

				return err
			},
			Message: "no games to fit: the dataset is nil, so there is nothing to estimate; " +
				"record at least one ranking with AddRanking first",
		},
		{
			Name:     "no rankings",
			Sentinel: plackettluce.ErrNoRankings,
			Trigger: func() error {
				_, err := plackettluce.Fit(plackettluce.NewDataset[string]())

				return err
			},
			Message: "no games to fit: the dataset holds 0 competitors and 0 rankings, " +
				"so there is nothing to estimate; record at least one ranking with AddRanking first",
		},
		{
			Name:     "ranking of one competitor",
			Sentinel: plackettluce.ErrInvalidRanking,
			Trigger: func() error {
				return plackettluce.NewDataset[string]().AddRanking([]string{"a"})
			},
			Message: "the ranking has 1 competitor, it needs at least two",
		},
		{
			Name:     "competitor twice in a ranking",
			Sentinel: plackettluce.ErrInvalidRanking,
			Trigger: func() error {
				return plackettluce.NewDataset[string]().AddRanking([]string{"a", "a"})
			},
			Message: "competitor a appears twice in the ranking, but every competitor may appear once",
		},
		{
			Name:     "competitor that does not compare equal to itself",
			Sentinel: plackettluce.ErrInvalidKey,
			Trigger: func() error {
				return plackettluce.NewDataset[float64]().AddRanking([]float64{math.NaN(), math.NaN()})
			},
			Message: "competitor 1 of the ranking, NaN, does not compare equal to itself, " +
				"so the dataset can never find it again",
		},
		{
			Name:     "competitor never first",
			Sentinel: plackettluce.ErrNeverFirst,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b"})
				data.AddRanking([]string{"b", "a"})
				data.AddRanking([]string{"a", "c"})
				data.AddRanking([]string{"b", "c"})
				_, err := plackettluce.Fit(data)

				return err
			},
			Message: "competitor c is never first in a ranking, but every competitor needs to be first in one",
		},
		{
			Name:     "competitor never below first",
			Sentinel: plackettluce.ErrNoFiniteEstimate,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b"})
				data.AddRanking([]string{"b", "c"})
				data.AddRanking([]string{"c", "b"})
				_, err := plackettluce.Fit(data)

				return err
			},
			Message: "competitor a is never ranked below first, but every competitor needs to be below first in one ranking",
		},
		{
			Name:     "missing skill",
			Sentinel: plackettluce.ErrMissingSkill,
			Trigger: func() error {
				data := plackettluce.NewDataset[string]()
				data.AddRanking([]string{"a", "b", "c"})
				data.AddRanking([]string{"b", "c", "a"})
				data.AddRanking([]string{"c", "a", "b"})
				_, err := plackettluce.LogLikelihood(map[string]plackettluce.Skill{"a": {Ability: 0}}, data)

				return err
			},
			Message: "competitor b has no skill, but every competitor of the dataset needs one",
		},
	}
}
