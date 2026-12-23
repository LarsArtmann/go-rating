// This file checks the predictions the TrueSkill system makes before a
// match: the published quality values of the reference module
// github.com/sublee/trueskill and forecast values computed independently.

package trueskill

import (
	"errors"
	"math"
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

const (
	// publishedTolerance halves the last digit of the reference module,
	// which prints every published value rounded to three decimals.
	publishedTolerance = 5e-4
	// tightTolerance compares values computed here with a short python3
	// script of the exact same formulas.
	tightTolerance = 1e-12
)

// winProbabilityFavourite is Phi((30 - 25) / sqrt(2 * beta^2 + 8.333^2 +
// (25/3)^2)) with beta = 25/6, the win chance of a skill of mean 30 and
// deviation 8.333 against a newcomer, printed with 17 significant digits by
// an independent python3 script.
const winProbabilityFavourite = 0.64783404720084781

// drawProbabilityNewcomers is 2 * Phi(margin / c) - 1 for two newcomers,
// with margin = Phi^-1(0.55) * sqrt(2) * beta and c the standard deviation
// of the difference of their performances, printed with 17 significant
// digits by an independent python3 script.
const drawProbabilityNewcomers = 0.044815497591259579

// newcomerSkill is the skill of a competitor with no match history, the
// reference's Rating() without arguments.
func newcomerSkill() Skill {
	return Skill{Mu: 25, Sigma: 25.0 / 3.0}
}

// rated is the skill of a competitor of mean mu and deviation sigma, the
// reference's Rating(mu, sigma).
func rated(mu, sigma float64) Skill {
	return Skill{Mu: mu, Sigma: sigma}
}

// newcomers returns a team of n newcomers.
func newcomers(n int) []Skill {
	team := make([]Skill, n)
	for i := range team {
		team[i] = newcomerSkill()
	}

	return team
}

// newcomerDuel returns two teams of n and m newcomers.
func newcomerDuel(n, m int) [][]Skill {
	return [][]Skill{newcomers(n), newcomers(m)}
}

// freeForAll returns n teams of one newcomer each.
func freeForAll(n int) [][]Skill {
	teams := make([][]Skill, n)
	for i := range teams {
		teams[i] = newcomers(1)
	}

	return teams
}

// qualityCase pairs a match shape with the quality the reference module
// publishes for it.
type qualityCase struct {
	name  string
	teams [][]Skill
	want  float64
}

// referenceQualityCases pairs match shapes with the quality values the
// reference module publishes, rounded to three decimals.
func referenceQualityCases() []qualityCase {
	return []qualityCase{
		{"one against one", newcomerDuel(1, 1), 0.447},
		{"two against two", newcomerDuel(2, 2), 0.447},
		{"four against four", newcomerDuel(4, 4), 0.447},
		{"one against a team of two", newcomerDuel(1, 2), 0.135},
		{"one against a team of three", newcomerDuel(1, 3), 0.012},
		{"one against a team of seven", newcomerDuel(1, 7), 0.000},
		{"free-for-all of three", freeForAll(3), 0.200},
		{"free-for-all of four", freeForAll(4), 0.089},
		{"free-for-all of five", freeForAll(5), 0.040},
		{"free-for-all of eight", freeForAll(8), 0.004},
		{"three uneven teams", [][]Skill{
			{rated(40, 4), rated(45, 3)},
			{rated(20, 7), rated(19, 6), rated(30, 9), rated(10, 4)},
			{rated(50, 5), rated(30, 2)},
		}, 0.367},
		{"one against a veteran", [][]Skill{newcomers(1), {rated(50, 12.5)}}, 0.110},
		{"upset two against two", [][]Skill{{rated(20, 8), rated(25, 6)}, {rated(35, 7), rated(40, 5)}}, 0.084},
		{
			"upset three against two",
			[][]Skill{{rated(28, 7), rated(27, 6), rated(26, 5)}, {rated(30, 4), rated(31, 3)}},
			0.254,
		},
		{"eight veterans in a free-for-all", [][]Skill{
			{rated(10, 8)},
			{rated(15, 7)},
			{rated(20, 6)},
			{rated(25, 5)},
			{rated(30, 4)},
			{rated(35, 3)},
			{rated(40, 2)},
			{rated(45, 1)},
		}, 0.000},
	}
}

// zeroQualityCases lists the matches the arithmetic cannot rate, which give
// exactly 0.
func zeroQualityCases() []qualityCase {
	return []qualityCase{
		{"no teams", nil, 0},
		{"single team", [][]Skill{newcomers(1)}, 0},
		{"NaN mean", [][]Skill{{rated(math.NaN(), 25.0/3.0), newcomerSkill()}}, 0},
	}
}

// TestQuality_Reference checks the match quality of Default against the
// values the reference module publishes and the matches it cannot rate.
func TestQuality_Reference(t *testing.T) {
	t.Parallel()

	ts := Default()

	for _, tt := range referenceQualityCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ts.Quality(tt.teams); math.Abs(got-tt.want) > publishedTolerance {
				t.Errorf("Quality = %g, want %v within %v", got, tt.want, publishedTolerance)
			}
		})
	}

	for _, tt := range zeroQualityCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ts.Quality(tt.teams); got != 0 {
				t.Errorf("Quality = %g, want exactly 0", got)
			}
		})
	}
}

// TestExpose checks the conservative leaderboard value of a skill.
func TestExpose(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("newcomer", func(t *testing.T) {
		t.Parallel()

		if got := ts.Expose(newcomerSkill()); got != 0 {
			t.Errorf("Expose = %g, want exactly 0", got)
		}
	})
	t.Run("established player", func(t *testing.T) {
		t.Parallel()

		if got := ts.Expose(rated(30, 2)); got != 24 {
			t.Errorf("Expose = %g, want exactly 24", got)
		}
	})
}

// errorCase describes an ExpectedScore call that must fail with want.
type errorCase struct {
	name   string
	skills []Skill
	want   error
}

// expectedScoreErrors lists the inputs ExpectedScore must reject.
func expectedScoreErrors() []errorCase {
	return []errorCase{
		{"three sides", []Skill{newcomerSkill(), newcomerSkill(), newcomerSkill()}, rating.ErrUnsupported},
		{"one side", []Skill{newcomerSkill()}, rating.ErrUnsupported},
		{"NaN skill", []Skill{rated(math.NaN(), 25.0/3.0), newcomerSkill()}, rating.ErrInvalidSkill},
		{"zero deviation", []Skill{rated(25, 0), newcomerSkill()}, rating.ErrInvalidSkill},
	}
}

// TestExpectedScore checks the expected score of a duel and the shapes
// ExpectedScore rejects.
func TestExpectedScore(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("two newcomers", func(t *testing.T) {
		t.Parallel()

		scores, err := ts.ExpectedScore([]Skill{newcomerSkill(), newcomerSkill()})
		if err != nil {
			t.Fatalf("ExpectedScore returned an error: %v", err)
		}

		if math.Abs(scores[0]-0.5) > publishedTolerance || math.Abs(scores[1]-0.5) > publishedTolerance {
			t.Errorf("expected scores = %v, want 0.5 and 0.5", scores)
		}

		if math.Abs(scores[0]+scores[1]-1) > tightTolerance {
			t.Errorf("expected scores sum to %g, want 1", scores[0]+scores[1])
		}
	})
	t.Run("higher mean wins more", func(t *testing.T) {
		t.Parallel()

		scores, err := ts.ExpectedScore([]Skill{newcomerSkill(), rated(35, 8)})
		if err != nil || scores[0] >= 0.5 || scores[1] <= 0.5 {
			t.Errorf("expected scores = %v (error %v), want the higher mean above 0.5", scores, err)
		}
	})

	for _, tt := range expectedScoreErrors() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := ts.ExpectedScore(tt.skills); !errors.Is(err, tt.want) {
				t.Errorf("ExpectedScore error = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestWinProbability checks the draw-free forecast of a duel, including a
// value computed independently from the formula of the reference module.
func TestWinProbability(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("two newcomers", func(t *testing.T) {
		t.Parallel()

		got := ts.WinProbability(newcomerSkill(), newcomerSkill())
		if math.Abs(got-0.5) > tightTolerance {
			t.Errorf("WinProbability = %g, want 0.5", got)
		}
	})
	t.Run("favourite against newcomer", func(t *testing.T) {
		t.Parallel()

		got := ts.WinProbability(rated(30, 8.333), newcomerSkill())
		if got <= 0.5 || got >= 1 {
			t.Errorf("WinProbability = %g, want strictly between 0.5 and 1", got)
		}

		if math.Abs(got-winProbabilityFavourite) > tightTolerance {
			t.Errorf("WinProbability = %g, want %g", got, winProbabilityFavourite)
		}
	})
}

// TestDrawProbability_Duel checks the assumed draw chance of a duel and the
// symmetry of the win forecast; the name TestDrawProbability is taken by an
// older test of the option of the same name.
func TestDrawProbability_Duel(t *testing.T) {
	t.Parallel()

	ts := Default()

	t.Run("two newcomers", func(t *testing.T) {
		t.Parallel()

		got := ts.DrawProbability(newcomerSkill(), newcomerSkill())
		if got <= 0 || got >= 0.1 {
			t.Errorf("DrawProbability = %g, want strictly between 0 and 0.1", got)
		}

		if math.Abs(got-drawProbabilityNewcomers) > tightTolerance {
			t.Errorf("DrawProbability = %g, want %g", got, drawProbabilityNewcomers)
		}
	})
	t.Run("win probabilities sum to one", func(t *testing.T) {
		t.Parallel()

		a, b := rated(30, 8.333), newcomerSkill()

		sum := ts.WinProbability(a, b) + ts.WinProbability(b, a)
		if math.Abs(sum-1) > tightTolerance {
			t.Errorf("WinProbability(a, b) + WinProbability(b, a) = %g, want 1", sum)
		}
	})
}
