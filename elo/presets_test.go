package elo

import (
	"testing"

	"github.com/larsartmann/go-rating/rating"
)

// TestFIDEBands rates the duels the FIDE bands decide: two newcomers share
// the K of the under-2400 rule, a draw moves nobody, and a rating of 2400
// leaves that rule for the band at 2400.
func TestFIDEBands(t *testing.T) {
	t.Parallel()

	system, err := New(FIDEBands()...)
	if err != nil {
		t.Fatalf("New(FIDEBands()...) error: %v", err)
	}

	// K 20 while the rating is under 2400: 1500 + 20*(1-0.5) = 1510 and
	// 1500 + 20*(0-0.5) = 1490.
	checkDuel(t, system, skill(1500), skill(1500), rating.Win, 1510, 1490, 3000)

	// A draw between equal ratings moves nobody.
	checkDuel(t, system, skill(1500), skill(1500), rating.Draw, 1500, 1500, 3000)

	// A rating of 2400 is in the band, so the favourite moves by K 10 while
	// the underdog keeps K 20. A gap of one class interval is worth ten
	// elevenths: 2400 + 10/11 = 2400.9090909090909 and
	// 2000 - 20/11 = 1998.1818181818182, so the sum 4400 loses 10/11.
	checkDuel(
		t, system, skill(2400), skill(2000), rating.Win,
		2400.9090909090909, 1998.1818181818182, 4399.090909090909,
	)
}

// TestUSChessFloor rates the duels the US Chess floor decides: a duel far
// above the floor is the classic update, and a loser below 100 stops at it.
func TestUSChessFloor(t *testing.T) {
	t.Parallel()

	system, err := New(USChessFloor()...)
	if err != nil {
		t.Fatalf("New(USChessFloor()...) error: %v", err)
	}

	// The floor of 100 sits far below the newcomers: the classic update,
	// 1500 + 32*(1-0.5) = 1516 and 1500 + 32*(0-0.5) = 1484.
	checkDuel(t, system, skill(1500), skill(1500), rating.Win, 1516, 1484, 3000)

	// 110 + 32*(0-0.5) = 94 falls below the floor and comes back at 100,
	// while 110 + 32*(1-0.5) = 126 wins: the sum 226 is not the input 220.
	checkDuel(t, system, skill(110), skill(110), rating.Loss, 100, 126, 226)
}
