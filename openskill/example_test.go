package openskill_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/openskill"
	"github.com/larsartmann/go-rating/rating"
)

// ExampleDefault rates three newcomers in finishing order with the default
// model and prints their posterior means.
func ExampleDefault() {
	system := openskill.Default()
	teams := []openskill.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 2}})
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	for _, s := range rated {
		fmt.Printf("%.2f\n", s.Mu)
	}
	// Output:
	// 27.87
	// 25.72
	// 21.41
}

// ExampleEpsilon rates three newcomers in finishing order with the
// Thurstone-Mosteller partial model at a wider draw margin and prints their
// posterior means.
func ExampleEpsilon() {
	system, err := openskill.New(openskill.ThurstoneMostellerPartial, openskill.Epsilon(0.5))
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	teams := []openskill.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 2}})
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	for _, s := range rated {
		fmt.Printf("%.2f\n", s.Mu)
	}
	// Output:
	// 27.13
	// 25.00
	// 22.87
}
