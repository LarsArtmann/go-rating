package openskill

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/larsartmann/go-rating/internal/mathx"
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

// modelNames are the names String returns, in the order of the constants.
var modelNames = [...]string{
	"plackett-luce",
	"bradley-terry-full",
	"bradley-terry-partial",
	"thurstone-mosteller-full",
	"thurstone-mosteller-partial",
}

// Reference defaults of a system, as the reference implementation uses them, the number of sigmas Ordinal subtracts from the mean, and the self win probability.
const (
	defaultMu, defaultSigma, defaultBeta, defaultTau = 25.0, defaultMu / 3, defaultMu / 6, defaultMu / 300
	defaultKappa, ordinalSigmas, selfWin             = 0.0001, 3, 0.5
)

// String returns the lowercase hyphenated name of the model.
func (m Model) String() string {
	if int(m) >= len(modelNames) {
		return fmt.Sprintf("model(%d)", uint8(m))
	}

	return modelNames[m]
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

// ErrInvalidOption is returned for a configuration value or skill a system cannot use.
var ErrInvalidOption = errors.New("openskill: invalid option")

// ErrOverflow is returned when the update overflowed for these skills.
var ErrOverflow = errors.New("openskill: the update overflowed for these skills")

// OpenSkill is a rating system using one of the Weng-Lin models.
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

// New returns a system for model configured with options. A model outside the five constants returns rating.ErrUnsupported; a value that is not finite or breaks its sign rule returns an error wrapping ErrInvalidOption.
func New(model Model, options ...Option) (*OpenSkill, error) {
	if model > ThurstoneMostellerPartial {
		return nil, fmt.Errorf("%w: model %d", rating.ErrUnsupported, uint8(model))
	}

	models := [...]rater{
		newPlackettLuce(),
		newBradleyTerryFull(),
		newBradleyTerryPartial(),
		newThurstoneMostellerFull(),
		newThurstoneMostellerPartial(),
	}

	o := &OpenSkill{
		modelConfig{beta: defaultBeta, kappa: defaultKappa},
		defaultMu,
		defaultSigma,
		defaultTau,
		models[model],
	}
	for _, option := range options {
		if err := option(o); err != nil {
			return nil, err
		}
	}

	if err := o.validate(); err != nil {
		return nil, err
	}

	return o, nil
}

// Default returns the Plackett-Luce system with the reference defaults.
func Default() *OpenSkill {
	o, _ := New(PlackettLuce)

	return o
}

// Newcomer returns the skill of a competitor with no history.
func (o *OpenSkill) Newcomer() Skill { return Skill{Mu: o.mu, Sigma: o.sigma} }

// validate checks every configuration value of the system.
func (o *OpenSkill) validate() error {
	return errors.Join(
		checkNumber("mu", o.mu, false, false),
		checkNumber("sigma", o.sigma, true, false),
		checkNumber("beta", o.beta, true, false),
		checkNumber("tau", o.tau, false, false),
		checkNumber("kappa", o.kappa, false, true),
	)
}

// checkNumber requires a finite value, optionally positive, optionally below one.
func checkNumber(name string, value float64, positive, belowOne bool) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || (positive && value <= 0) || (!positive && value < 0) ||
		(belowOne && value >= 1) {
		return fmt.Errorf("%w: %s %v", ErrInvalidOption, name, value)
	}

	return nil
}

// checkSkill requires a finite mean and a finite positive sigma.
func checkSkill(skill Skill) error {
	switch {
	case math.IsNaN(skill.Mu) || math.IsInf(skill.Mu, 0) || math.IsNaN(skill.Sigma) || math.IsInf(skill.Sigma, 0):
		return fmt.Errorf("%w: mu %v sigma %v", rating.ErrNonFiniteSkill, skill.Mu, skill.Sigma)
	case skill.Sigma <= 0:
		return fmt.Errorf("%w: sigma %v", ErrInvalidOption, skill.Sigma)
	}

	return nil
}

// checkTeams requires at least two non-empty teams of valid skills and a match, empty when nil, that fits them.
func checkTeams(teams [][]Skill, m *rating.Match) error {
	members := make([]int, len(teams))
	for i, team := range teams {
		if len(team) == 0 {
			return fmt.Errorf("%w: team %d is empty", rating.ErrUnsupported, i)
		}

		members[i] = len(team)
		for _, skill := range team {
			if err := checkSkill(skill); err != nil {
				return err
			}
		}
	}

	if m == nil {
		m = &rating.Match{}
	}

	return rating.CheckMatch(members, *m)
}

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

	order := make([]int, len(squads))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(squads[a].rank, squads[b].rank) })

	sorted := make([]squad, len(order))
	for i, index := range order {
		sorted[i] = squads[index]
	}

	rated := o.model.rate(&o.modelConfig, sorted)
	for i, squad := range rated {
		for _, skill := range squad.skills {
			if err := checkSkill(skill); err != nil {
				return nil, fmt.Errorf("%w: team %d: %w", ErrOverflow, order[i], err)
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

		squads[i] = squad{rank: rank, weights: teamWeights}

		for _, skill := range team {
			skill.Sigma = math.Sqrt(skill.Sigma*skill.Sigma + tau*tau)
			squads[i].skills = append(squads[i].skills, skill)
		}
	}

	return squads
}

// teamRatingsFor validates the teams and returns their summed team ratings.
func (o *OpenSkill) teamRatingsFor(teams [][]Skill) ([]teamRating, error) {
	if err := checkTeams(teams, nil); err != nil {
		return nil, err
	}

	return teamRatings(buildSquads(teams, nil, nil, 0)), nil
}

// PredictWin returns the probability of each team winning the match.
func (o *OpenSkill) PredictWin(teams [][]Skill) ([]float64, error) {
	ratings, err := o.teamRatingsFor(teams)
	if err != nil {
		return nil, err
	}

	if len(ratings) == 2 {
		win := o.pairWin(ratings[0], ratings[1])

		return []float64{win, 1 - win}, nil
	}

	wins, total := make([]float64, len(ratings)), 0.0
	for i, a := range ratings {
		for _, b := range ratings {
			wins[i] += o.pairWin(a, b)
		}

		wins[i] = (wins[i] - selfWin) / float64(len(ratings)-1) // a team also beat itself, at one half
		total += wins[i]
	}

	for i := range wins {
		wins[i] /= total
	}

	return wins, nil
}

// pairWin returns the probability that team a beats team b.
func (o *OpenSkill) pairWin(a, b teamRating) float64 {
	return mathx.NormalCDF((a.mu - b.mu) / o.pairScale(a, b))
}

// pairScale returns the standard deviation of the performance difference of two teams.
func (o *OpenSkill) pairScale(a, b teamRating) float64 {
	return math.Sqrt(2*o.beta*o.beta + a.sigmaSquared + b.sigmaSquared)
}

// PredictDraw returns the probability that the match ends in a draw.
func (o *OpenSkill) PredictDraw(teams [][]Skill) (float64, error) {
	ratings, err := o.teamRatingsFor(teams)
	if err != nil {
		return 0, err
	}

	players, sum := 0, 0.0
	for _, team := range teams {
		players += len(team)
	}
	// The margin within which a result counts as a draw, for that many players.
	margin := math.Sqrt(float64(players)) * o.beta * mathx.NormalCDFInverse((1+1/float64(players))/2)

	for i, a := range ratings {
		for _, b := range ratings[i+1:] {
			scale := o.pairScale(a, b)
			sum += mathx.NormalCDF((margin-a.mu+b.mu)/scale) - mathx.NormalCDF((b.mu-a.mu-margin)/scale)
		}
	}

	return sum / float64(len(ratings)*(len(ratings)-1)/2), nil
}

// ExpectedScore returns each side's probability of winning the match.
func (o *OpenSkill) ExpectedScore(s []Skill) ([]float64, error) { return o.PredictWin(singles(s)) }

// WinProbability returns the probability that a beats b when draws are impossible.
func (o *OpenSkill) WinProbability(a, b Skill) float64 {
	wins, err := o.PredictWin(singles([]Skill{a, b}))
	if err != nil {
		return 0
	}

	return wins[0]
}

// DrawProbability returns the probability that a match between a and b is a draw.
func (o *OpenSkill) DrawProbability(a, b Skill) float64 {
	draw, err := o.PredictDraw(singles([]Skill{a, b}))
	if err != nil {
		return 0
	}

	return draw
}

// Ordinal returns the conservative ranking key of the skill.
func (o *OpenSkill) Ordinal(s Skill) float64 { return s.Mu - ordinalSigmas*s.Sigma }
