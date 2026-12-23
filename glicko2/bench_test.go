// This file benchmarks the rating period and the idle period of the Glicko-2 system on a newcomer's skill, whose posterior each later iteration rates again.

package glicko2

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkRatePeriod_OneGame measures one RatePeriod call per iteration.
// The first iteration rates a newcomer against a single game, and every
// later iteration rates the posterior of the previous one, a winning
// streak, and that is what the number describes.
func BenchmarkRatePeriod_OneGame(b *testing.B) {
	system := Default()
	player := system.Newcomer()
	game := Game{Opponent: system.Newcomer(), Outcome: rating.Win}

	var skill Skill

	var err error

	b.ReportAllocs()

	for b.Loop() {
		skill, err = system.RatePeriod(player, game)
		if err != nil {
			break
		}

		player = skill
	}

	if err != nil {
		b.Fatal(err)
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}

// BenchmarkRatePeriod_FifteenGames measures one RatePeriod call per
// iteration over fifteen games in one slice, built once before the loop
// and passed once per call as variadic arguments. The first iteration
// rates a newcomer and every later iteration rates the posterior of the
// previous one, a fifteen-game winning streak, and that is what the
// number describes.
func BenchmarkRatePeriod_FifteenGames(b *testing.B) {
	system := Default()
	player := system.Newcomer()

	games := make([]Game, 15)

	for index := range games {
		games[index] = Game{Opponent: system.Newcomer(), Outcome: rating.Win}
	}

	var skill Skill

	var err error

	b.ReportAllocs()

	for b.Loop() {
		skill, err = system.RatePeriod(player, games...)
		if err != nil {
			break
		}

		player = skill
	}

	if err != nil {
		b.Fatal(err)
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}

// BenchmarkIdle measures one Idle call for a newcomer over ten idle periods.
func BenchmarkIdle(b *testing.B) {
	system := Default()
	player := system.Newcomer()

	var skill Skill

	var err error

	b.ReportAllocs()

	for b.Loop() {
		skill, err = system.Idle(player, 10)
		if err != nil {
			break
		}

		player = skill
	}

	if err != nil {
		b.Fatal(err)
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}
