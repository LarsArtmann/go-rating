package openskill

import (
	"fmt"
	"math"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	matchranks "github.com/larsartmann/go-rating/internal/ranks"
	"github.com/larsartmann/go-rating/rating"
)

// Model selects one of the five Weng-Lin models.
type Model uint8

// The five Weng-Lin models.
const (
	PlackettLuce              Model = iota // Plackett-Luce with the full pair approximation.
	BradleyTerryFull                       // Bradley-Terry with the full pair approximation.
	BradleyTerryPartial                    // Bradley-Terry with the partial pair approximation.
	ThurstoneMostellerFull                 // Thurstone-Mosteller with the full pair approximation.
	ThurstoneMostellerPartial              // Thurstone-Mosteller with the partial pair approximation.
)

// Reference defaults of a system, as the reference implementation uses them, the number of sigmas Ordinal subtracts from the mean, and the self win probability.
const (
	defaultMu, defaultSigma, defaultBeta, defaultTau = 25.0, defaultMu / 3, defaultMu / 6, defaultMu / 300
	defaultKappa, ordinalSigmas, selfWin             = 0.0001, 3, 0.5
)

// String returns the lowercase hyphenated name of the model.
func (m Model) String() string {
	switch m {
	case PlackettLuce:
		return "plackett-luce"
	case BradleyTerryFull:
		return "bradley-terry-full"
	case BradleyTerryPartial:
		return "bradley-terry-partial"
	case ThurstoneMostellerFull:
		return "thurstone-mosteller-full"
	case ThurstoneMostellerPartial:
		return "thurstone-mosteller-partial"
	}

	return fmt.Sprintf("model(%d)", uint8(m))
}

// Option configures an OpenSkill system in New.
type Option func(*OpenSkill) error

// Mu sets the mean of a newcomer.
func Mu(mu float64) Option {
	return func(o *OpenSkill) error {
		o.mu = mu

		return nil
	}
}

// Sigma sets the standard deviation of a newcomer.
func Sigma(sigma float64) Option {
	return func(o *OpenSkill) error {
		o.sigma = sigma

		return nil
	}
}

// Beta sets the performance noise shared by every model.
func Beta(beta float64) Option {
	return func(o *OpenSkill) error {
		o.beta = beta

		return nil
	}
}

// Tau sets the dynamics factor added to every sigma before a match.
func Tau(tau float64) Option {
	return func(o *OpenSkill) error {
		o.tau = tau

		return nil
	}
}

// Kappa sets the floor that keeps variances positive.
func Kappa(kappa float64) Option {
	return func(o *OpenSkill) error {
		o.kappa = kappa

		return nil
	}
}

// ErrInvalidOption is returned for a configuration value or skill a system cannot use, for a nil option, and by the zero value of a system and by a nil pointer, which every method treats as the zero value.
var ErrInvalidOption error = errorfamily.NewRejection("openskill.invalid_option", "invalid option")

// ErrOverflow is returned when the update overflowed for these skills. No
// model reaches it on a mean alone, as far as 1e300 from the others, since
// the Plackett-Luce model reduces each of its sums by the largest quotient
// it holds; every model reaches it only above a sigma of about 1.34e154,
// where its square leaves the float64 range.
var ErrOverflow error = errorfamily.NewRejection("openskill.overflow", "the update overflowed for these skills")

// OpenSkill is a rating system using one of the Weng-Lin models. A system
// comes from New or Default, and every method that can return an error
// rejects the zero value, and a nil pointer with it, with an error wrapping
// ErrInvalidOption.
type OpenSkill struct {
	modelConfig

	mu, sigma, tau float64
	model          rater
}

var (
	_ rating.TeamSystem[Skill]   = (*OpenSkill)(nil) // OpenSkill rates teams.
	_ rating.Predictor[Skill]    = (*OpenSkill)(nil) // OpenSkill predicts scores.
	_ rating.WinPredictor[Skill] = (*OpenSkill)(nil) // OpenSkill predicts wins.
)

// New returns a system for model configured with options, none of which may be nil. A model outside the five constants returns rating.ErrUnsupported; a value that is not finite or breaks its sign rule, or a nil option, returns an error wrapping ErrInvalidOption.
func New(model Model, options ...Option) (*OpenSkill, error) {
	if model > ThurstoneMostellerPartial {
		return nil, errorcontext.Of(rating.ErrUnsupported,
			"model is %d, it must be one of the five Model constants", model)
	}

	models := [...]rater{
		newPlackettLuce(),
		newBradleyTerryFull(),
		newBradleyTerryPartial(),
		newThurstoneMostellerFull(),
		newThurstoneMostellerPartial(),
	}

	system := &OpenSkill{
		modelConfig{beta: defaultBeta, kappa: defaultKappa},
		defaultMu,
		defaultSigma,
		defaultTau,
		models[model],
	}

	if err := system.configure(options); err != nil {
		return nil, err
	}

	return system, nil
}

// Default returns the Plackett-Luce system with the reference defaults.
func Default() *OpenSkill {
	o, _ := New(PlackettLuce)

	return o
}

// Newcomer returns the skill of a competitor with no history. A nil pointer
// answers the zero skill, as the zero value does.
func (o *OpenSkill) Newcomer() Skill {
	if o == nil {
		return Skill{Mu: 0, Sigma: 0}
	}

	return Skill{Mu: o.mu, Sigma: o.sigma}
}

// singles wraps every skill in its own one-member team.
func singles(skills []Skill) [][]Skill {
	teams := make([][]Skill, len(skills))
	for i, skill := range skills {
		teams[i] = []Skill{skill}
	}

	return teams
}

// Rate returns the posterior skills after the sides finished the match m, each
// side as a one-member team through rating.RateSingles. The zero value of a
// system, and a nil pointer with it, is rejected first. Every side has one
// member, so nil weights count every side as 1 and any other weights count
// every side as 2, whatever their values; RateTeams says how weights are read.
func (o *OpenSkill) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	if err := o.check(); err != nil {
		return nil, err
	}

	return rating.RateSingles(o, skills, m)
}

// RateTeams returns the posterior skills after the teams finished the match m.
// The zero value of a system, and a nil pointer with it, is rejected first.
//
// The weights of m are relative to each other within a team, as the
// reference implementation reads them, and not a share of the match: the
// weights of every team are rescaled onto the range 1 to 2. A team of one
// member therefore always counts 2, and a team whose weights are all equal
// counts 1 for every member, whatever their values. Nil weights count every
// member as 1, so a weight of 0 does not mean that the member did not play.
func (o *OpenSkill) RateTeams(teams [][]Skill, m rating.Match) ([][]Skill, error) {
	if err := o.checkMatch(teams, &m); err != nil {
		return nil, err
	}

	sides := buildSides(teams, m.Ranks, m.Weights, o.tau)

	return o.rateSides(sides)
}

// rateSides rates the sides with the model in ascending rank order, where
// ties keep the input order, and returns the posterior skills of every team
// in input order; a skill the update overflowed is an error wrapping
// ErrOverflow.
func (o *OpenSkill) rateSides(sides []side) ([][]Skill, error) {
	order := matchranks.RankOrder(sideRanks(sides))

	sorted := make([]side, len(order))
	for i, index := range order {
		sorted[i] = sides[index]
	}

	rated := o.model.rate(&o.modelConfig, sorted)
	for i, s := range rated {
		for member, skill := range s.skills {
			if err := checkPosterior(order[i], member, skill); err != nil {
				return nil, err
			}
		}
	}

	result := make([][]Skill, len(sides))
	for i, s := range rated {
		result[order[i]] = s.skills
	}

	return result, nil
}

// buildSides copies every skill with the dynamics applied, attaches the normalized weights and the rank: the index of its first occurrence in the ascending ranks, and sums the copied skills into the collective rating.
func buildSides(teams [][]Skill, ranks []int, weights [][]float64, tau float64) []side {
	sorted := slices.Clone(ranks)
	slices.Sort(sorted)

	sides := make([]side, len(teams))
	for i, team := range teams {
		rank, teamWeights := i, []float64(nil)
		if ranks != nil {
			rank = slices.Index(sorted, ranks[i])
		}

		if weights != nil {
			teamWeights = normalizeWeights(weights[i])
		}

		sides[i].rank, sides[i].weights = rank, teamWeights

		for _, skill := range team {
			skill.Sigma = math.Sqrt(skill.Sigma*skill.Sigma + tau*tau)
			sides[i].skills = append(sides[i].skills, skill)
		}

		sides[i].teamRating = ratingOf(sides[i].skills)
	}

	return sides
}

// sideRanks returns the rank of every side, in order.
func sideRanks(sides []side) []int {
	ranks := make([]int, len(sides))
	for i, s := range sides {
		ranks[i] = s.rank
	}

	return ranks
}

// sidesFor validates the teams and returns their sides, each with the collective rating summed from its members.
func (o *OpenSkill) sidesFor(teams [][]Skill) ([]side, error) {
	if err := o.checkMatch(teams, nil); err != nil {
		return nil, err
	}

	return buildSides(teams, nil, nil, 0), nil
}
