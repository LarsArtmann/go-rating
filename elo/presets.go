// This file holds the presets of the classic system: named rating rules whose
// numbers come from a federation's publication, each returning the options
// that configure Elo with it.

package elo

// The K factors and the band boundary of the FIDE K-factor bands, from
// clause 8.3.3 of the FIDE Rating Regulations effective from 1 March 2024
// (FIDE Handbook B022024): K 20 while the rating remains under 2400 and
// K 10 once the rating has reached 2400.
const (
	fideKUnder2400 = 20.0
	fideBand2400   = 2400.0
	fideKFrom2400  = 10.0
)

// usChessFloorRating is the lowest rating floor of the US Chess rating
// system, the floor to which every rating can fall (Mark E. Glickman, The US
// Chess Rating System, the rating floors section).
const usChessFloorRating = 100.0

// FIDEBands returns the options that rate with the K-factor bands of the
// FIDE Rating Regulations (FIDE Handbook B022024, clause 8.3.3): K 20 while
// the rating remains under 2400 and K 10 from a rating of 2400. The rules of
// that clause that do not key on the rating are not expressible here: K 40
// for a player new to the rating list until 30 games are completed, K 40 for
// a player until the end of the year of their 18th birthday while rated
// under 2300, and the rule that keeps K 10 after 2400 is reached even when
// the rating drops below it again.
func FIDEBands() []Option {
	return []Option{K(fideKUnder2400), Schedule(Band{From: fideBand2400, K: fideKFrom2400})}
}

// USChessFloor returns the options that rate with the rating floor of the US
// Chess rating system: no rating falls below 100. The higher floors of that
// system, which tie a floor to a player's highest established rating, are
// not expressible here, because an Elo skill carries no history of a highest
// rating.
func USChessFloor() []Option {
	return []Option{Floor(usChessFloorRating)}
}
