package openskill

import (
	"fmt"
	"math"
	"slices"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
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

// ErrInvalidOption is returned for a configuration value or skill a system cannot use, and for a nil option.
var ErrInvalidOption error = errorfamily.NewRejection("openskill.invalid_option", "invalid option")

// ErrOverflow is returned when the update overflowed for these skills.
var ErrOverflow error = errorfamily.NewRejection("openskill.overflow", "the update overflowed for these skills")

// OpenSkill is a rating system using one of the Weng-Lin models. A system
// comes from New or Default: the zero value has no model and panics when it
// rates a match.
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

	for position, option := range options {
		if option == nil {
			return nil, errorcontext.NilOption(ErrInvalidOption, position)
		}

		if err := option(system); err != nil {
			return nil, err
		}
	}

	if err := system.validate(); err != nil {
		return nil, err
	}

	return system, nil
}

// Default returns the Plackett-Luce system with the reference defaults.
func Default() *OpenSkill {
	o, _ := New(PlackettLuce)

	return o
}

// Newcomer returns the skill of a competitor with no history.
func (o *OpenSkill) Newcomer() Skill { return Skill{Mu: o.mu, Sigma: o.sigma} }

// singles wraps every skill in its own one-member team.
func singles(skills []Skill) [][]Skill {
	teams := make([][]Skill, len(skills))
	for i, skill := range skills {
		teams[i] = []Skill{skill}
	}

	return teams
}

// Rate returns the posterior skills after the sides finished the match m.
func (o *OpenSkill) Rate(skills []Skill, m rating.Match) ([]Skill, error) {
	rated, err := o.RateTeams(singles(skills), m)
	if err != nil {
		return nil, err
	}

	return slices.Concat(rated...), nil
}

// RateTeams returns the posterior skills after the teams finished the match m.
func (o *OpenSkill) RateTeams(teams [][]Skill, m rating.Match) ([][]Skill, error) {
	if err := checkTeams(teams, &m); err != nil {
		return nil, err
	}

	squads := buildSquads(teams, m.Ranks, m.Weights, o.tau)

	order := rating.RankOrder(squadRanks(squads))

	sorted := make([]squad, len(order))
	for i, index := range order {
		sorted[i] = squads[index]
	}

	rated := o.model.rate(&o.modelConfig, sorted)
	for i, squad := range rated {
		for member, skill := range squad.skills {
			if err := checkPosterior(order[i], member, skill); err != nil {
				return nil, err
			}
		}
	}

	result := make([][]Skill, len(teams))
	for i, squad := range rated {
		result[order[i]] = squad.skills
	}

	return result, nil
}

// buildSquads copies every skill with the dynamics applied and attaches the normalized weights and the rank: the index of its first occurrence in the ascending ranks.
func buildSquads(teams [][]Skill, ranks []int, weights [][]float64, tau float64) []squad {
	sorted := slices.Clone(ranks)
	slices.Sort(sorted)

	squads := make([]squad, len(teams))
	for i, team := range teams {
		rank, teamWeights := i, []float64(nil)
		if ranks != nil {
			rank = slices.Index(sorted, ranks[i])
		}

		if weights != nil {
			teamWeights = normalizeWeights(weights[i])
		}

		squads[i].rank, squads[i].weights = rank, teamWeights

		for _, skill := range team {
			skill.Sigma = math.Sqrt(skill.Sigma*skill.Sigma + tau*tau)
			squads[i].skills = append(squads[i].skills, skill)
		}
	}

	return squads
}

// squadRanks returns the rank of every squad, in order.
func squadRanks(squads []squad) []int {
	ranks := make([]int, len(squads))
	for i, s := range squads {
		ranks[i] = s.rank
	}

	return ranks
}

// teamRatingsFor validates the teams and returns their summed team ratings.
func (o *OpenSkill) teamRatingsFor(teams [][]Skill) ([]teamRating, error) {
	if err := checkTeams(teams, nil); err != nil {
		return nil, err
	}

	return teamRatings(buildSquads(teams, nil, nil, 0)), nil
}
