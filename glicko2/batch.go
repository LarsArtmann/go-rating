// This file holds the keyed rating period of Glicko-2: one keyed game of a period, and RatePeriods, which rates one period for every player of a roster at once.

package glicko2

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/duel"
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/rating"
)

// ErrSelfGame is returned when a game of a rating period names the same key
// on both of its sides: a player cannot play itself.
var ErrSelfGame error = errorfamily.NewRejection("glicko2.self_game", "a game cannot pit a player against itself")

// PeriodGame is one keyed game of a rating period: Outcome is Player's
// result against Opponent.
type PeriodGame[K comparable] struct {
	Player   K              `json:"player"`
	Opponent K              `json:"opponent"`
	Outcome  rating.Outcome `json:"outcome"`
}

// RatePeriods rates one rating period for every player of a roster at once:
// games holds each game once, from one player's side, and both of its sides
// are rated, the opponent's side with the opposite outcome, as Duel does; the
// return holds one posterior Skill per key. Every game is rated against the
// skills at the end of the previous period: a key of priors keeps the skill
// stored there and any other key rates from the system's newcomer skill, so a
// nil priors map rates every player as a newcomer; a key without a game idles
// one period through Idle, so no games idle the whole roster. The zero value
// of a system is an error wrapping ErrInvalidOption, an unusable skill in the
// priors one wrapping rating.ErrInvalidSkill, a key that does not compare
// equal to itself one wrapping rating.ErrInvalidKey, a game whose two keys
// are equal one wrapping ErrSelfGame, an outcome other than win, draw or loss
// one wrapping rating.ErrUnsupported and a period without a finite float64
// result one wrapping ErrNoConvergence, each naming its key or game index.
// Every rejection happens before the first player is rated, returns a nil
// map and leaves the inputs unchanged.
func RatePeriods[K comparable](system *Glicko2, priors map[K]Skill, games []PeriodGame[K]) (map[K]Skill, error) {
	if err := duel.CheckSystem(system, ErrInvalidOption); err != nil {
		return nil, err
	}

	if err := checkPriors(priors); err != nil {
		return nil, err
	}

	if err := checkGames(games); err != nil {
		return nil, err
	}

	period := newPeriod(system, priors, games)

	posteriors := make(map[K]Skill, len(period))

	for key, seat := range period {
		skill, err := seat.rate(system)
		if err != nil {
			return nil, err
		}

		posteriors[key] = skill
	}

	return posteriors, nil
}

// seat is one player's place in a rating period: the skill it brought into
// the period and the games it plays, each against the skill its opponent
// brought into the same period.
type seat struct {
	prior Skill
	games []Game
}

// rate returns the player's posterior skill: the games it plays make its
// period through RatePeriod, and a period without games is one idle period
// through Idle.
func (s seat) rate(system *Glicko2) (Skill, error) {
	if len(s.games) == 0 {
		return system.Idle(s.prior, 1)
	}

	return system.RatePeriod(s.prior, s.games...)
}

// newPeriod gives every key of the period its seat: a key of priors keeps
// the skill stored there, any other key starts from the system's newcomer
// skill, and each game joins the seat of both of its sides, the opponent's
// with the opposite outcome, against the skills both brought into the period,
// never against a posterior computed inside the call.
func newPeriod[K comparable](system *Glicko2, priors map[K]Skill, games []PeriodGame[K]) map[K]seat {
	period := make(map[K]seat, len(priors))

	for key, skill := range priors {
		period[key] = seat{prior: skill, games: nil}
	}

	for _, game := range games {
		player := priorOf(system, priors, game.Player)
		opponent := priorOf(system, priors, game.Opponent)

		playerSeat, seated := period[game.Player]
		if !seated {
			playerSeat = seat{prior: player, games: nil}
		}

		playerSeat.games = append(playerSeat.games, Game{Opponent: opponent, Outcome: game.Outcome})
		period[game.Player] = playerSeat

		rivalSeat, seated := period[game.Opponent]
		if !seated {
			rivalSeat = seat{prior: opponent, games: nil}
		}

		rivalSeat.games = append(rivalSeat.games, Game{Opponent: player, Outcome: game.Outcome.Opposite()})
		period[game.Opponent] = rivalSeat
	}

	return period
}

// priorOf returns the skill a key brought into the period: the priors map's
// when it holds the key and the system's newcomer skill when it does not.
func priorOf[K comparable](system *Glicko2, priors map[K]Skill, key K) Skill {
	if skill, known := priors[key]; known {
		return skill
	}

	return system.Newcomer()
}

// checkPriors rejects a priors entry the period cannot use: a key that does
// not compare equal to itself and a skill Glicko-2 cannot rate, each naming
// its key.
func checkPriors[K comparable](priors map[K]Skill) error {
	for key, skill := range priors {
		if err := checkKey(key); err != nil {
			return err
		}

		if err := checkSkill(skill); err != nil {
			return errorcontext.In(err, "player %v", key)
		}
	}

	return nil
}

// checkGames rejects the first game of the slice the period cannot rate, in
// input order.
func checkGames[K comparable](games []PeriodGame[K]) error {
	for index, game := range games {
		if err := checkGame(index, game); err != nil {
			return err
		}
	}

	return nil
}

// checkGame rejects one keyed game: a key that does not compare equal to
// itself, a game whose two keys are equal and an outcome other than win,
// draw or loss, each naming its game index and its key.
func checkGame[K comparable](index int, game PeriodGame[K]) error {
	if err := checkKey(game.Player); err != nil {
		return errorcontext.In(err, "the player of game %d", index)
	}

	if err := checkKey(game.Opponent); err != nil {
		return errorcontext.In(err, "the opponent of game %d", index)
	}

	if game.Player == game.Opponent {
		return errorcontext.Of(ErrSelfGame, "game %d pits %v against itself", index, game.Player)
	}

	if err := duel.CheckOutcome(game.Outcome); err != nil {
		return errorcontext.In(err, "game %d", index)
	}

	return nil
}

// checkKey rejects a key that does not compare equal to itself, such as a
// NaN float: no result map can find such a key again.
func checkKey[K comparable](key K) error {
	if _, finds := map[K]struct{}{key: {}}[key]; finds {
		return nil
	}

	return errorcontext.Of(rating.ErrInvalidKey,
		"the key %v does not compare equal to itself, so no result map can find it again", key)
}
