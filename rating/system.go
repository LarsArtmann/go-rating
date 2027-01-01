package rating

// System is the contract every rating algorithm in the library implements: it
// creates the skill of a competitor with no history and updates skills after a
// match. The type parameter S is the concrete Skill type the system rates with.
//
// A system comes from the constructor of its package, New or Default. The
// zero value of a system is no system: every method that can return an error
// rejects it with an error wrapping the package's ErrInvalidOption. Newcomer
// has no error to return, so on the zero value it returns the zero skill.
type System[S Skill] interface {
	// Newcomer returns the skill of a competitor with no history.
	Newcomer() S
	// Rate returns the posterior skills after the sides with the given prior
	// skills finished the match described by m.
	//
	// Skills must contain at least two entries, one per side. The inputs are
	// never modified, the results keep the input order, and an invalid match
	// returns one of this package's errors.
	Rate(skills []S, m Match) ([]S, error)
}

// Duel is a System that can also rate a single competitor against another.
type Duel[S Skill] interface {
	System[S]
	// Duel returns both skills after a played against b and finished with
	// outcome, seen from a's side.
	Duel(a, b S, outcome Outcome) (S, S, error)
}

// TeamSystem is a System that can also rate sides that are teams of
// competitors.
type TeamSystem[S Skill] interface {
	System[S]
	// RateTeams is Rate for sides that are teams of competitors: m.Ranks has
	// one entry per team and m.Weights one slice per team member.
	RateTeams(teams [][]S, m Match) ([][]S, error)
}

// Predictor estimates the expected score before a match.
type Predictor[S Skill] interface {
	// ExpectedScore returns, for each side, its expected score from playing
	// every other side once: a win is one point and a draw half a point. Two
	// sides of a system without an uncertainty model sum to one; a system with
	// uncertainty can return values that sum to less than one when the sides'
	// uncertainties differ. With more than two sides a system answers with its
	// own forecast of the match, so the quantity is the one the system's doc
	// comment names. A shape the system cannot predict returns ErrUnsupported.
	ExpectedScore(skills []S) ([]float64, error)
}

// WinPredictor forecasts the result of one competitor against another as
// probabilities.
type WinPredictor[S Skill] interface {
	// WinProbability is the probability that a beats b when draws are
	// impossible.
	WinProbability(a, b S) float64
	// DrawProbability is the probability that a match between a and b is a
	// draw.
	DrawProbability(a, b S) float64
}
