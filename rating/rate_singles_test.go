package rating_test

import (
	"errors"
	"slices"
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
