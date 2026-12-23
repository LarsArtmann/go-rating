// This file benchmarks the rating period and the idle period of the Glicko-2 system on a newcomer's skill.

package glicko2

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkRatePeriod_OneGame measures one RatePeriod call for a newcomer
// against a single game.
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

// BenchmarkRatePeriod_FifteenGames measures one RatePeriod call for a
// newcomer against fifteen games in one slice, built once before the loop
// and passed once per call as variadic arguments.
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
