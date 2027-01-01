package whr_test

import (
	"math"
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/whr"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "whr", sentinels()...)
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
		errcontract.Rejection("whr.negative_day", whr.ErrNegativeDay),
		errcontract.Rejection("whr.self_game", whr.ErrSelfGame),
		errcontract.Rejection("whr.invalid_key", whr.ErrInvalidKey),
		errcontract.Rejection("whr.no_games", whr.ErrNoGames),
		errcontract.Rejection("whr.invalid_option", whr.ErrInvalidOption),
	}
}

// paths lists every error path of the package, the options first.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "nil option",
			Sentinel: whr.ErrInvalidOption,
			Trigger: func() error {
				data := whr.NewDataset[string]()
				_ = data.AddGame(0, "a", "b")
				_, err := whr.Fit(data, whr.Option(nil))

				return err
			},
			Message: "option 1 is nil, it must be one of the option functions of the package",
		},
		{
			Name:     "zero drift",
			Sentinel: whr.ErrInvalidOption,
			Trigger: func() error {
				data := whr.NewDataset[string]()
				_ = data.AddGame(0, "a", "b")
				_, err := whr.Fit(data, whr.Drift(0))

				return err
			},
			Message: "drift is 0, it must be finite and positive",
		},
		{
			Name:     "zero iterations",
			Sentinel: whr.ErrInvalidOption,
			Trigger: func() error {
				data := whr.NewDataset[string]()
				_ = data.AddGame(0, "a", "b")
				_, err := whr.Fit(data, whr.Iterations(0))

				return err
			},
			Message: "iterations is 0, it must be positive",
		},
		{
			Name:     "negative prior wins",
			Sentinel: whr.ErrInvalidOption,
			Trigger: func() error {
				data := whr.NewDataset[string]()
				_ = data.AddGame(0, "a", "b")
				_, err := whr.Fit(data, whr.PriorWins(-1))

				return err
			},
			Message: "prior wins is -1, it must be finite and not negative",
		},
		{
			Name:     "negative day",
			Sentinel: whr.ErrNegativeDay,
			Trigger: func() error {
				return whr.NewDataset[string]().AddGame(-1, "a", "b")
			},
			Message: "day is -1, days start at zero",
		},
		{
			Name:     "self game",
			Sentinel: whr.ErrSelfGame,
			Trigger: func() error {
				return whr.NewDataset[string]().AddGame(0, "a", "a")
			},
			Message: "a plays against themselves on day 0, but a game needs two competitors",
		},
		{
			Name:     "invalid winner key",
			Sentinel: whr.ErrInvalidKey,
			Trigger: func() error {
				return whr.NewDataset[float64]().AddGame(0, math.NaN(), 1)
			},
			Message: "the winner of a game on day 0 does not compare equal to itself, so no dataset can count it",
		},
		{
			Name:     "invalid loser key",
			Sentinel: whr.ErrInvalidKey,
			Trigger: func() error {
				return whr.NewDataset[float64]().AddGame(0, 1, math.NaN())
			},
			Message: "the loser of a game on day 0 does not compare equal to itself, so no dataset can count it",
		},
		{
			Name:     "nil dataset",
			Sentinel: whr.ErrNoGames,
			Trigger: func() error {
				var data *whr.Dataset[string]

				_, err := whr.Fit(data)

				return err
			},
			Message: "no games to fit: the dataset is nil, so there is nothing to estimate; " +
				"record at least one game with AddGame first",
		},
		{
			Name:     "no games",
			Sentinel: whr.ErrNoGames,
			Trigger: func() error {
				_, err := whr.Fit(whr.NewDataset[string]())

				return err
			},
			Message: "no games to fit: the dataset holds 0 competitors and 0 games, " +
				"so there is nothing to estimate; record at least one game with AddGame first",
		},
	}
}
