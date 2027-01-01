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

// ExampleRatePeriods rates one rating period of a two-player roster at once:
// the game is entered once, from anna's side, and both skills move against
// what they brought into the period, anna above 1500 and bela below it.
func ExampleRatePeriods() {
	system := glicko2.Default()
	priors := map[string]glicko2.Skill{"anna": system.Newcomer(), "bela": system.Newcomer()}
	games := []glicko2.PeriodGame[string]{
		{Player: "anna", Opponent: "bela", Outcome: rating.Win},
	}

	after, err := glicko2.RatePeriods(system, priors, games)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("anna %.2f, bela %.2f\n", after["anna"].Rating, after["bela"].Rating)
	// Output: anna 1662.31, bela 1337.69
}
