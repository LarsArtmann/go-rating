package elo_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// TestZeroValue proves that every method of the system that can return an
// error rejects the zero value of the system with ErrInvalidOption and the
// message that tells the caller to build it with New or Default.
func TestZeroValue(t *testing.T) {
	t.Parallel()

	const wantMessage = "the system is the zero value, build it with New or Default"

	newcomer := elo.Default().Newcomer()
	skills := []elo.Skill{newcomer, newcomer}

	for _, tc := range []struct {
		name string
		call func(system *elo.Elo) error
	}{
		{"Duel", func(system *elo.Elo) error {
			_, _, err := system.Duel(newcomer, newcomer, rating.Win)

			return err
		}},
		{"Rate", func(system *elo.Elo) error {
			_, err := system.Rate(skills, rating.Match{})

			return err
		}},
		{"ExpectedScore", func(system *elo.Elo) error {
			_, err := system.ExpectedScore(skills)

			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(new(elo.Elo))
			if !errors.Is(err, elo.ErrInvalidOption) {
				t.Fatalf("%s on the zero value gave error %v, want %v", tc.name, err, elo.ErrInvalidOption)
			}

			if !strings.HasSuffix(err.Error(), wantMessage) {
				t.Fatalf("%s on the zero value gave error %q, want the suffix %q", tc.name, err.Error(), wantMessage)
			}
		})
	}
}
