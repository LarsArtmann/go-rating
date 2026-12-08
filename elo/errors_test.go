package elo_test

import (
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/internal/errcontract"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "elo",
		errcontract.Rejection("elo.invalid_option", elo.ErrInvalidOption),
	)
}
