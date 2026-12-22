package rating_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// spySkill is a minimal rating.Skill for the teamSpy double; score holds
// whatever the double decides a skill counts as.
type spySkill struct {
	score float64
}

// Score is the point estimate on the system's native scale.
func (s spySkill) Score() float64 {
	return s.score
}

// teamSpy is a rating.TeamSystem[spySkill] test double: RateTeams validates the
// match the way the package does, records the member count of every team it
// receives and rates every team as one skill whose score sums the members'
// scores plus the side's rank.
type teamSpy struct {
	gotMembers []int
}

// Newcomer returns a skill of score zero; the tests rate concrete skills.
func (s *teamSpy) Newcomer() spySkill {
	return spySkill{}
}

// Rate exists to satisfy the System half of the TeamSystem interface: it
// wraps every skill in a one-member team and rates through RateTeams.
func (s *teamSpy) Rate(skills []spySkill, m rating.Match) ([]spySkill, error) {
	teams := make([][]spySkill, len(skills))
	for i, skill := range skills {
		teams[i] = []spySkill{skill}
	}

	rated, err := s.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	out := make([]spySkill, len(rated))
	for i, team := range rated {
		out[i] = team[0]
	}

	return out, nil
}

// RateTeams checks the match with CheckMatch, records the team sizes it
// received and returns, per team, one member whose score sums the team's
// scores plus the side's rank, where nil ranks mean the input order.
func (s *teamSpy) RateTeams(teams [][]spySkill, m rating.Match) ([][]spySkill, error) {
	members := make([]int, len(teams))
	for i, team := range teams {
		members[i] = len(team)
	}

	if err := rating.CheckMatch(members, m); err != nil {
		return nil, err
	}

	s.gotMembers = members

	out := make([][]spySkill, len(teams))
	for side, team := range teams {
		sum := 0.0
		for _, skill := range team {
			sum += skill.Score()
		}

		rank := side
		if m.Ranks != nil {
			rank = m.Ranks[side]
		}

		out[side] = []spySkill{{score: sum + float64(rank)}}
	}

	return out, nil
}

// teamDuel is a team system that answers Rate with teams skills and
// RateTeams with teams of members skills each, whatever the match.
type teamDuel struct {
	teams   int
	members int
}

func (teamDuel) Newcomer() tally {
	return tally{score: 1500}
}

func (t teamDuel) Rate(_ []tally, _ rating.Match) ([]tally, error) {
	return make([]tally, t.teams), nil
}

func (teamDuel) Duel(a, b tally, _ rating.Outcome) (tally, tally, error) {
	return a, b, nil
}

func (t teamDuel) RateTeams(_ [][]tally, _ rating.Match) ([][]tally, error) {
	answer := make([][]tally, t.teams)
	for index := range answer {
		answer[index] = make([]tally, t.members)
	}

	return answer, nil
}

// TestRateSingles proves the adapter with the double: every skill arrives as a
// one-member team, the results come back one per side in input order and a
// match the team system rejects comes back with the same error and no result.
func TestRateSingles(t *testing.T) {
	t.Parallel()

	spy := &teamSpy{}
	skills := []spySkill{{score: 10}, {score: 20}, {score: 30}}

	got, err := rating.RateSingles(spy, skills, rating.Match{Ranks: []int{2, 0, 1}})
	if err != nil {
		t.Fatalf("RateSingles returned error: %v", err)
	}

	if want := []spySkill{{score: 12}, {score: 20}, {score: 31}}; !slices.Equal(got, want) {
		t.Errorf("RateSingles = %v, want %v", got, want)
	}

	if want := []int{1, 1, 1}; !slices.Equal(spy.gotMembers, want) {
		t.Errorf("received team sizes = %v, want %v", spy.gotMembers, want)
	}

	rejected, err := rating.RateSingles(&teamSpy{}, []spySkill{{score: 10}}, rating.Match{})
	if !errors.Is(err, rating.ErrTooFewSides) {
		t.Errorf("RateSingles error = %v, want %v", err, rating.ErrTooFewSides)
	}

	if rejected != nil {
		t.Errorf("RateSingles = %v, want nil slice on error", rejected)
	}
}

// TestRateSingles_TrueSkill checks that the adapter returns exactly what the
// TrueSkill Rate of the same three skills and match returns.
func TestRateSingles_TrueSkill(t *testing.T) {
	t.Parallel()

	system := trueskill.Default()
	skills := []trueskill.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}
	m := rating.Match{Ranks: []int{2, 0, 1}}

	got, err := rating.RateSingles(system, skills, m)
	if err != nil {
		t.Fatalf("RateSingles returned error: %v", err)
	}

	want, err := system.Rate(skills, m)
	if err != nil {
		t.Fatalf("Rate returned error: %v", err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("RateSingles = %v, want %v", got, want)
	}
}

// TestRateSinglesResultCount rejects the result of a team system whose shape
// does not match the match: the error wraps ErrResultCount and names the
// numbers, and the result is nil. teamDuel answers every team with zero
// skills, so the want of the last row is what the system returned, not what
// it received: a well-formed result passes unchanged.
func TestRateSinglesResultCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		system  rating.TeamSystem[tally]
		want    []tally
		message string
	}{
		{
			name:    "one team too few",
			system:  teamDuel{teams: 1, members: 1},
			want:    nil,
			message: "the system returned 1 team, but the match has 2 sides",
		},
		{
			name:    "one team too many",
			system:  teamDuel{teams: 3, members: 1},
			want:    nil,
			message: "the system returned 3 teams, but the match has 2 sides",
		},
		{
			name:    "empty team",
			system:  teamDuel{teams: 2, members: 0},
			want:    nil,
			message: "the system returned 0 skills for side 0, but the side has 1 competitor",
		},
		{
			name:    "two-member team",
			system:  teamDuel{teams: 2, members: 2},
			want:    nil,
			message: "the system returned 2 skills for side 0, but the side has 1 competitor",
		},
		{
			name:    "one team of one skill per side",
			system:  teamDuel{teams: 2, members: 1},
			want:    []tally{{score: 0}, {score: 0}},
			message: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			skills := []tally{{score: 1500}, {score: 1500}}
			got, err := rating.RateSingles(tt.system, skills, rating.Match{})

			if tt.message == "" {
				if err != nil {
					t.Fatalf("RateSingles returned error: %v", err)
				}

				if !slices.Equal(got, tt.want) {
					t.Errorf("RateSingles = %v, want %v", got, tt.want)
				}

				return
			}

			if !errors.Is(err, rating.ErrResultCount) {
				t.Fatalf("RateSingles error = %v, want %v", err, rating.ErrResultCount)
			}

			if !strings.Contains(err.Error(), tt.message) {
				t.Errorf("RateSingles error = %q, want it to say %q", err.Error(), tt.message)
			}

			if got != nil {
				t.Errorf("RateSingles = %v, want nil slice on error", got)
			}
		})
	}
}

// TestRateSinglesNilSystem checks that RateSingles without a team system
// answers with ErrNilSystem and a nil slice instead of a panic, whether the
// system is a nil interface or a typed nil pointer.
func TestRateSinglesNilSystem(t *testing.T) {
	t.Parallel()

	newcomer := trueskill.Default().Newcomer()

	tests := []struct {
		name   string
		system rating.TeamSystem[trueskill.Skill]
		skills []trueskill.Skill
	}{
		{"nil system", nil, []trueskill.Skill{newcomer, newcomer}},
		{"nil pointer system", (*trueskill.TrueSkill)(nil), []trueskill.Skill{newcomer, newcomer}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := rating.RateSingles(tc.system, tc.skills, rating.Match{})
			checkNilSystem(t, err, got == nil)
		})
	}
}
