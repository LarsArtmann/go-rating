package rating_test

import (
	"testing"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// TestSentinels checks the error contract of every sentinel of the package.
func TestSentinels(t *testing.T) {
	t.Parallel()

	errcontract.Assert(t, "rating", sentinels()...)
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
		errcontract.Rejection("rating.too_few_sides", rating.ErrTooFewSides),
		errcontract.Rejection("rating.rank_count", rating.ErrRankCount),
		errcontract.Rejection("rating.negative_rank", rating.ErrNegativeRank),
		errcontract.Rejection("rating.weight_count", rating.ErrWeightCount),
		errcontract.Rejection("rating.invalid_weight", rating.ErrInvalidWeight),
		errcontract.Rejection("rating.invalid_skill", rating.ErrInvalidSkill),
		errcontract.Rejection("rating.unsupported", rating.ErrUnsupported),
		errcontract.Orchestration("rating.skill_type", rating.ErrSkillType),
		errcontract.Orchestration("rating.nil_system", rating.ErrNilSystem),
		errcontract.Rejection("rating.duplicate_key", rating.ErrDuplicateKey),
		errcontract.Rejection("rating.invalid_key", rating.ErrInvalidKey),
		errcontract.Orchestration("rating.not_team_system", rating.ErrNotTeamSystem),
		errcontract.Orchestration("rating.result_count", rating.ErrResultCount),
	}
}

// tally is the skill of the test systems: an integer score.
type tally struct {
	score int
}

func (t tally) Score() float64 {
	return float64(t.score)
}

// scaled is a skill of another type than tally.
type scaled struct {
	value float64
}

func (s scaled) Score() float64 {
	return s.value
}

// duel is a duel system that refuses a negative score with ErrInvalidSkill.
type duel struct{}

func (duel) Newcomer() tally {
	return tally{score: 1500}
}

func (d duel) Rate(skills []tally, m rating.Match) ([]tally, error) {
	return rating.Pairwise(d).Rate(skills, m)
}

func (duel) Duel(a, b tally, _ rating.Outcome) (tally, tally, error) {
	if a.score < 0 || b.score < 0 {
		return tally{}, tally{}, rating.ErrInvalidSkill
	}

	return tally{score: a.score + 1}, tally{score: b.score - 1}, nil
}

// paths lists every error path of the package, file by file in the order of
// the source.
func paths() []errcontract.Path {
	return []errcontract.Path{
		{
			Name:     "one side",
			Sentinel: rating.ErrTooFewSides,
			Trigger: func() error {
				return rating.CheckMatch([]int{1}, rating.Match{})
			},
			Message: "the match has 1 side, it needs at least two",
		},
		{
			Name:     "rank count",
			Sentinel: rating.ErrRankCount,
			Trigger: func() error {
				return rating.CheckMatch([]int{1, 1}, rating.Match{Ranks: []int{0}})
			},
			Message: "Ranks has 1 entry for 2 sides, but every side needs one",
		},
		{
			Name:     "negative rank",
			Sentinel: rating.ErrNegativeRank,
			Trigger: func() error {
				return rating.CheckMatch([]int{1, 1}, rating.Match{Ranks: []int{0, -1}})
			},
			Message: "side 1 has rank -1, but a rank cannot be negative",
		},
		{
			Name:     "weight count",
			Sentinel: rating.ErrWeightCount,
			Trigger: func() error {
				return rating.CheckMatch([]int{1, 1}, rating.Match{Weights: [][]float64{{1}}})
			},
			Message: "Weights has 1 entry for 2 sides, but every side needs one",
		},
		{
			Name:     "weight count of a side",
			Sentinel: rating.ErrWeightCount,
			Trigger: func() error {
				return rating.CheckMatch([]int{2, 1}, rating.Match{Weights: [][]float64{{1}, {1}}})
			},
			Message: "side 0 has 1 weight for 2 members, but every member needs one",
		},
		{
			Name:     "negative weight",
			Sentinel: rating.ErrInvalidWeight,
			Trigger: func() error {
				return rating.CheckMatch([]int{1, 1}, rating.Match{Weights: [][]float64{{-1}, {1}}})
			},
			Message: "side 0 member 0 has weight -1, it must be finite and non-negative",
		},
		{
			Name:     "nil system of a pairwise system",
			Sentinel: rating.ErrNilSystem,
			Trigger: func() error {
				_, err := rating.Pairwise[tally](nil).Rate(nil, rating.Match{})

				return err
			},
			Message: "the duel of the pairwise system is nil, it must be a system built by its package, such as Default()",
		},
		{
			Name:     "partial play in a pairwise duel",
			Sentinel: rating.ErrUnsupported,
			Trigger: func() error {
				skills := []tally{{score: 1500}, {score: 1500}}
				_, err := rating.Pairwise(duel{}).Rate(skills, rating.Match{Weights: [][]float64{{0.5}, {1}}})

				return err
			},
			Message: "side 0 member 0 has weight 0.5, but a pairwise duel rates only a weight of 1",
		},
		{
			Name:     "duel that refuses a skill",
			Sentinel: rating.ErrInvalidSkill,
			Trigger: func() error {
				skills := []tally{{score: -1}, {score: 1500}}
				_, err := rating.Pairwise(duel{}).Rate(skills, rating.Match{})

				return err
			},
			Message: "the duel between sides 0 and 1: a skill holds a value its system cannot use",
		},
		{
			Name:     "nil system of an erased system",
			Sentinel: rating.ErrNilSystem,
			Trigger: func() error {
				_, err := rating.Erase[tally](nil).Rate(nil, rating.Match{})

				return err
			},
			Message: "the system of the erased system is nil, it must be a system built by its package, such as Default()",
		},
		{
			Name:     "nil skill",
			Sentinel: rating.ErrSkillType,
			Trigger: func() error {
				_, err := rating.Erase(duel{}).Rate([]rating.Skill{nil}, rating.Match{})

				return err
			},
			Message: "position 0 holds <nil>, it must hold a skill of the wrapped system's type",
		},
		{
			Name:     "skill of another type",
			Sentinel: rating.ErrSkillType,
			Trigger: func() error {
				_, err := rating.Erase(duel{}).Rate([]rating.Skill{scaled{value: 1500}}, rating.Match{})

				return err
			},
			Message: "position 0 holds rating_test.scaled, it must hold a skill of the wrapped system's type",
		},
		{
			Name:     "nil system of a table",
			Sentinel: rating.ErrNilSystem,
			Trigger: func() error {
				_, err := rating.NewTable[string, tally](nil).Record([]string{"a", "b"}, rating.Match{})

				return err
			},
			Message: "the system of the table is nil, it must be a system built by its package, such as Default()",
		},
		{
			Name:     "competitor on two sides",
			Sentinel: rating.ErrDuplicateKey,
			Trigger: func() error {
				_, err := rating.NewTable[string, tally](duel{}).Record([]string{"a", "a"}, rating.Match{})

				return err
			},
			Message: "competitor a is on two sides of the match, but a competitor can be on only one",
		},
		{
			Name:     "system that rates no teams",
			Sentinel: rating.ErrNotTeamSystem,
			Trigger: func() error {
				table := rating.NewTable[string, tally](duel{})
				_, err := table.RecordTeams([][]string{{"a"}, {"b"}}, rating.Match{})

				return err
			},
			Message: "rating_test.duel does not rate teams, but RecordTeams needs a system that does",
		},
		{
			Name:     "skill count",
			Sentinel: rating.ErrResultCount,
			Trigger: func() error {
				table := rating.NewTable[string, tally](teamDuel{teams: 1, members: 1})
				_, err := table.Record([]string{"a", "b"}, rating.Match{})

				return err
			},
			Message: "the system returned 1 skill, but the match has 2 sides",
		},
		{
			Name:     "team count",
			Sentinel: rating.ErrResultCount,
			Trigger: func() error {
				table := rating.NewTable[string, tally](teamDuel{teams: 1, members: 1})
				_, err := table.RecordTeams([][]string{{"a"}, {"b"}}, rating.Match{})

				return err
			},
			Message: "the system returned 1 team, but the match has 2 sides",
		},
		{
			Name:     "member count of a team",
			Sentinel: rating.ErrResultCount,
			Trigger: func() error {
				table := rating.NewTable[string, tally](teamDuel{teams: 2, members: 1})
				_, err := table.RecordTeams([][]string{{"a"}, {"b", "c"}}, rating.Match{})

				return err
			},
			Message: "the system returned 1 skill for team 1, but the team has 2 members",
		},
		{
			Name:     "team count of RateSingles",
			Sentinel: rating.ErrResultCount,
			Trigger: func() error {
				skills := []tally{{score: 1500}, {score: 1500}}
				_, err := rating.RateSingles(teamDuel{teams: 1, members: 1}, skills, rating.Match{})

				return err
			},
			Message: "the system returned 1 team, but the match has 2 sides",
		},
		{
			Name:     "skill count of a side of RateSingles",
			Sentinel: rating.ErrResultCount,
			Trigger: func() error {
				skills := []tally{{score: 1500}, {score: 1500}}
				_, err := rating.RateSingles(teamDuel{teams: 2, members: 0}, skills, rating.Match{})

				return err
			},
			Message: "the system returned 0 skills for side 0, but the side has 1 competitor",
		},
	}
}
