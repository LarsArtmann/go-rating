// This file benchmarks the rating period and the idle period of the original Glicko system on a newcomer's skill, whose posterior each later iteration rates again.

package glicko

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// BenchmarkRatePeriod_OneGame measures one RatePeriod call against a single
// game. The first iteration rates a newcomer, every later iteration rates the
// posterior of the previous one on a winning streak, and that is what the
// number describes.
func BenchmarkRatePeriod_OneGame(b *testing.B) {
	system := Default()
	player := system.Newcomer()
	game := Game{Opponent: system.Newcomer(), Outcome: rating.Win}

	b.ReportAllocs()

	for b.Loop() {
		skill, err := system.RatePeriod(player, game)
		if err != nil {
			b.Fatal(err)
		}

		player = skill
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}

// BenchmarkRatePeriod_FifteenGames measures one RatePeriod call against
// fifteen games in one slice, built once before the loop and passed once per
// call. The first iteration rates a newcomer, every later iteration rates the
// posterior of the previous one on a winning streak, and that is what the
// number describes.
func BenchmarkRatePeriod_FifteenGames(b *testing.B) {
	system := Default()
	player := system.Newcomer()

	games := make([]Game, 15)

	for index := range games {
		games[index] = Game{Opponent: system.Newcomer(), Outcome: rating.Win}
	}

	b.ReportAllocs()

	for b.Loop() {
		skill, err := system.RatePeriod(player, games...)
		if err != nil {
			b.Fatal(err)
		}

		player = skill
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}

// BenchmarkIdle measures one Idle call for a newcomer over ten idle periods.
func BenchmarkIdle(b *testing.B) {
	system := Default()
	player := system.Newcomer()

	b.ReportAllocs()

	for b.Loop() {
		skill, err := system.Idle(player, 10)
		if err != nil {
			b.Fatal(err)
		}

		player = skill
	}

	if player.Rating <= 0 || player.Deviation <= 0 {
		b.Fatal("implausible skill")
	}
}
