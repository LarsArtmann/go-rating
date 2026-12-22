package glicko2_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/rating"
)

// ExampleDefault rates the player of Glickman's 2012 example (1500, 200, 0.06)
// against one opponent (1400, 30, 0.06) and prints the updated skill.
func ExampleDefault() {
	system := glicko2.Default()
	player := glicko2.Skill{Rating: 1500, Deviation: 200, Volatility: 0.06}
	opponent := glicko2.Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}

	after, err := system.RatePeriod(player, glicko2.Game{Opponent: opponent, Outcome: rating.Win})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("rating %.2f, deviation %.2f, volatility %.2f\n", after.Rating, after.Deviation, after.Volatility)
	// Output: rating 1563.56, deviation 175.40, volatility 0.06
}
