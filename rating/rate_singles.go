package rating

import (
	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// RateSingles rates a match of individual competitors with a system that
// rates teams: every skill becomes a one-member team, and the posterior
// skills come back in input order, one per side. A system that is nil or a
// nil pointer is no system: RateSingles answers with an error wrapping
// ErrNilSystem and no result, before the skills are looked at. An error of
// the team system comes back unchanged. A system that returns another number
// of teams than the match has sides, or a team of another size than one, gets
// an error wrapping ErrResultCount, and the result is nil.
func RateSingles[S Skill](system TeamSystem[S], skills []S, m Match) ([]S, error) {
	if nilSystem(system) {
		return nil, errorcontext.Of(ErrNilSystem,
			"the team system of RateSingles is nil, it must be a system built by its package, such as Default()")
	}

	teams := make([][]S, len(skills))
	for i, skill := range skills {
		teams[i] = []S{skill}
	}

	rated, err := system.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	if err := checkSinglesResultCount(rated, len(skills)); err != nil {
		return nil, err
	}

	singles := make([]S, len(rated))
	for i, team := range rated {
		singles[i] = team[0]
	}

	return singles, nil
}

// checkSinglesResultCount reports whether rated holds one team per side with
// one skill each, wrapping ErrResultCount when it does not.
func checkSinglesResultCount[S any](rated [][]S, sides int) error {
	if len(rated) != sides {
		return resultCountError("team", sides, len(rated))
	}

	for side, team := range rated {
		if len(team) != 1 {
			return errorcontext.Of(ErrResultCount, "the system returned %s for side %d, but the side has %s",
				errorcontext.Count(len(team), "skill"), side, errorcontext.Count(1, "competitor"))
		}
	}

	return nil
}
