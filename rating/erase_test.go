package rating

import (
	"errors"
	"testing"
)

// straySkill is a skill of a foreign type: it satisfies Skill but is not the
// tally the wrapped test duel rates with, so Erase must reject it.
type straySkill struct{ value float64 }

func (s straySkill) Score() float64 { return s.value }

func TestEraseNewcomer(t *testing.T) {
	t.Parallel()

	skill := Erase(newTallyDuel(10)).Newcomer()

	got, ok := skill.(tally)
	if !ok {
		t.Fatalf("Newcomer returned %T, want rating.tally", skill)
	}

	if got.Points != 10 {
		t.Errorf("newcomer points = %v, want 10", got.Points)
	}
}

func TestEraseRate(t *testing.T) {
	t.Parallel()

	anySystem := Erase(newTallyDuel(10))

	tests := []struct {
		name string
		m    Match
		want []float64
	}{
		{"win", Match{}, []float64{11, 9}},
		{"draw", Tie(2), []float64{10, 10}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			posterior, err := anySystem.Rate([]Skill{tally{10}, tally{10}}, tc.m)
			if err != nil {
				t.Fatalf("Rate(%v) returned error: %v", tc.m, err)
			}

			if len(posterior) != len(tc.want) {
				t.Fatalf("Rate returned %d skills, want %d", len(posterior), len(tc.want))
			}

			for pos, skill := range posterior {
				got, ok := skill.(tally)
				if !ok {
					t.Fatalf("posterior[%d] has type %T, want rating.tally", pos, skill)
				}

				if got.Points != tc.want[pos] {
					t.Errorf("posterior[%d].Points = %v, want %v", pos, got.Points, tc.want[pos])
				}
			}
		})
	}
}

func TestEraseRateSkillType(t *testing.T) {
	t.Parallel()

	anySystem := Erase(newTallyDuel(10))

	tests := []struct {
		name   string
		skills []Skill
	}{
		{"foreign type at second position", []Skill{tally{10}, straySkill{10}}},
		{"nil element", []Skill{tally{10}, nil}},
		{"all elements foreign", []Skill{straySkill{10}, straySkill{10}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			posterior, err := anySystem.Rate(tc.skills, Match{})
			if !errors.Is(err, ErrSkillType) {
				t.Fatalf("Rate error = %v, want ErrSkillType", err)
			}

			if posterior != nil {
				t.Errorf("Rate returned %v, want no results", posterior)
			}
		})
	}
}

func TestEraseRateWrappedError(t *testing.T) {
	t.Parallel()

	anySystem := Erase(newTallyDuel(10))

	posterior, err := anySystem.Rate([]Skill{tally{10}}, Match{})
	if !errors.Is(err, ErrTooFewSides) {
		t.Fatalf("Rate error = %v, want ErrTooFewSides", err)
	}

	if posterior != nil {
		t.Errorf("Rate returned %v, want no results", posterior)
	}
}
