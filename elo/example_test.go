package elo_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// ExampleDefault rates a duel between two newcomers with the default system
// and prints the winner and the loser.
func ExampleDefault() {
	system := elo.Default()

	winner, loser, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Win)
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Printf("%.2f %.2f\n", winner.Rating, loser.Rating)
	// Output: 1516.00 1484.00
}
