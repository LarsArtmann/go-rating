package rating

import (
	"errors"
	"math"
	"testing"
)

// floatTolerance is the acceptable absolute error when comparing floating
// point results to their expected values.
const floatTolerance = 1e-9

// testSkill is a minimal Uncertain implementation with fixed values.
type testSkill struct {
	score       float64
	uncertainty float64
}

func (s testSkill) Score() float64       { return s.score }
func (s testSkill) Uncertainty() float64 { return s.uncertainty }

// almostEqual reports whether a and b agree within floatTolerance.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) <= floatTolerance
}

func TestOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		o        Outcome
		points   float64
		opposite Outcome
		text     string
	}{
		{"win", Win, 1, Loss, "win"},
		{"draw", Draw, 0.5, Draw, "draw"},
		{"loss", Loss, 0, Win, "loss"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.o.Points(); !almostEqual(got, tc.points) {
				t.Errorf("Points() = %v, want %v", got, tc.points)
			}

			if got := tc.o.Opposite(); got != tc.opposite {
				t.Errorf("Opposite() = %v, want %v", got, tc.opposite)
			}

			if got := tc.o.String(); got != tc.text {
				t.Errorf("String() = %q, want %q", got, tc.text)
			}
		})
	}
}

func TestTie(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		sides int
	}{
		{"two sides", 2},
		{"five sides", 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := Tie(tc.sides)
			if len(m.Ranks) != tc.sides {
				t.Fatalf("len(Ranks) = %d, want %d", len(m.Ranks), tc.sides)
			}

			for side, rank := range m.Ranks {
				if rank != 0 {
					t.Errorf("Ranks[%d] = %d, want 0", side, rank)
				}
			}
		})
	}
}

func TestCheckMatchAccepts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		members []int
		m       Match
	}{
		{"zero match with one member per side", []int{1, 1}, Match{}},
		{"nil ranks with three sides", []int{1, 1, 1}, Match{}},
		{"ranks of right length", []int{2, 1}, Match{Ranks: []int{0, 1}}},
		{"nil weights", []int{2, 1}, Match{Ranks: []int{0, 1}}},
		{"weights of right shape with zero weight", []int{2, 1}, Match{Weights: [][]float64{{1, 0}, {0.5}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := CheckMatch(tc.members, tc.m); err != nil {
				t.Errorf("CheckMatch() = %v, want nil", err)
			}
		})
	}
}

func TestCheckMatchRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		members []int
		m       Match
		wantErr error
	}{
		{"one side", []int{1}, Match{}, ErrTooFewSides},
		{"no sides", nil, Match{}, ErrTooFewSides},
		{"rank count wrong", []int{1, 1}, Match{Ranks: []int{0}}, ErrRankCount},
		{"negative rank", []int{2, 1}, Match{Ranks: []int{0, -1}}, ErrNegativeRank},
		{"weight side count wrong", []int{1, 1}, Match{Weights: [][]float64{{1}}}, ErrWeightCount},
		{"weight member count wrong", []int{2, 1}, Match{Weights: [][]float64{{1}, {}}}, ErrWeightCount},
		{"negative weight", []int{1, 1}, Match{Weights: [][]float64{{-1}, {1}}}, ErrInvalidWeight},
		{"nan weight", []int{1, 1}, Match{Weights: [][]float64{{math.NaN()}, {1}}}, ErrInvalidWeight},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := CheckMatch(tc.members, tc.m); !errors.Is(err, tc.wantErr) {
				t.Errorf("CheckMatch() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestConservative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		skill testSkill
		z     float64
		want  float64
	}{
		{"subtracts z deviations", testSkill{score: 25, uncertainty: 5}, 2, 15},
		{"zero z keeps the score", testSkill{score: 25, uncertainty: 5}, 0, 25},
		{"no uncertainty keeps the score", testSkill{score: 25}, 3, 25},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := Conservative(tc.skill, tc.z); !almostEqual(got, tc.want) {
				t.Errorf("Conservative() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestConfidence(t *testing.T) {
	t.Parallel()

	t.Run("below newcomer uncertainty", func(t *testing.T) {
		t.Parallel()

		got := Confidence(testSkill{uncertainty: 2}, testSkill{uncertainty: 5})
		if got <= 0 || got >= 1 {
			t.Fatalf("Confidence() = %v, want strictly between 0 and 1", got)
		}
	})

	tests := []struct {
		name        string
		uncertainty float64
		newcomerDev float64
		want        float64
	}{
		{"at newcomer uncertainty", 5, 5, 0},
		{"zero uncertainty", 0, 5, 1},
		{"zero newcomer uncertainty", 3, 0, 1},
		// More uncertain than the newcomer: raw value is negative, so the clamp floors it.
		{"above newcomer uncertainty clamps", 10, 5, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := Confidence(testSkill{uncertainty: tc.uncertainty}, testSkill{uncertainty: tc.newcomerDev})
			if !almostEqual(got, tc.want) {
				t.Errorf("Confidence() = %v, want %v", got, tc.want)
			}
		})
	}
}
