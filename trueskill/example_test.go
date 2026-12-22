package trueskill_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/rating"
	"github.com/larsartmann/go-rating/trueskill"
)

// ExampleDefault rates a win between two newcomers with the default system
// and prints their new means.
func ExampleDefault() {
	system := trueskill.Default()

	rated, err := system.Rate([]trueskill.Skill{system.Newcomer(), system.Newcomer()}, rating.Match{})
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Printf("%.2f %.2f\n", rated[0].Mu, rated[1].Mu)
	// Output: 29.40 20.60
}
