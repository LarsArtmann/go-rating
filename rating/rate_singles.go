package rating

// RateSingles rates a match of individual competitors with a system that
// rates teams: every skill becomes a one-member team, and the posterior
// skills come back in input order, one per side. An error of the team system
// comes back unchanged.
func RateSingles[S Skill](system TeamSystem[S], skills []S, m Match) ([]S, error) {
	teams := make([][]S, len(skills))
	for i, skill := range skills {
		teams[i] = []S{skill}
	}

	rated, err := system.RateTeams(teams, m)
	if err != nil {
		return nil, err
	}

	singles := make([]S, len(rated))
	for i, team := range rated {
		singles[i] = team[0]
	}

	return singles, nil
}
