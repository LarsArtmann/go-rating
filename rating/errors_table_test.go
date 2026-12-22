package rating_test

import (
	"math"

	"github.com/larsartmann/go-rating/internal/errcontract"
	"github.com/larsartmann/go-rating/rating"
)

// tablePaths lists the error paths of table.go, table_keys.go, table_teams.go
// and rate_singles.go, in the order of the source; paths in errors_test.go
// adds them to its own rows.
func tablePaths() []errcontract.Path {
	return []errcontract.Path{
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
			Name:     "key that does not compare equal to itself in Set",
			Sentinel: rating.ErrInvalidKey,
			Trigger: func() error {
				return rating.NewTable[float64, tally](duel{}).Set(math.NaN(), tally{})
			},
			Message: "the key NaN does not compare equal to itself, so no table can find it again",
		},
		{
			Name:     "key that does not compare equal to itself on a side",
			Sentinel: rating.ErrInvalidKey,
			Trigger: func() error {
				_, err := rating.NewTable[float64, tally](duel{}).Record([]float64{1, math.NaN()}, rating.Match{})

				return err
			},
			Message: "the key of side 1 does not compare equal to itself, so no table can find it again",
		},
		{
			Name:     "key that does not compare equal to itself in a team",
			Sentinel: rating.ErrInvalidKey,
			Trigger: func() error {
				table := rating.NewTable[float64, tally](teamDuel{teams: 2, members: 1})
				_, err := table.RecordTeams([][]float64{{1, math.NaN()}, {2}}, rating.Match{})

				return err
			},
			Message: "the key of team 0 member 1 does not compare equal to itself, so no table can find it again",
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
			Name:     "nil team system of RateSingles",
			Sentinel: rating.ErrNilSystem,
			Trigger: func() error {
				_, err := rating.RateSingles[tally](nil, nil, rating.Match{})

				return err
			},
			Message: "the team system of RateSingles is nil, it must be a system built by its package, such as Default()",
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
