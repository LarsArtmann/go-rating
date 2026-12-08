package whr_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/whr"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "whr",
		errcontract.Rejection("whr.negative_day", whr.ErrNegativeDay),
		errcontract.Rejection("whr.self_game", whr.ErrSelfGame),
		errcontract.Rejection("whr.no_games", whr.ErrNoGames),
		errcontract.Rejection("whr.invalid_option", whr.ErrInvalidOption),
	)
}
