package rating_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

func ExamplePairwise() {
	system := rating.Pairwise(elo.Default())
	newcomers := []elo.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

	post, err := system.Rate(newcomers, rating.Match{Ranks: []int{0, 1, 1}})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, s := range post {
		fmt.Printf("%.2f\n", s.Rating)
	}
	// Output:
	// 1531.26
	// 1484.03
	// 1484.70
}

func ExampleErase() {
	system := rating.Erase(elo.Default())

	post, err := system.Rate([]rating.Skill{system.Newcomer(), system.Newcomer()}, rating.Match{})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, s := range post {
		fmt.Printf("%.2f\n", s.Score())
	}
	// Output:
	// 1516.00
	// 1484.00
}

func ExampleNewTable() {
	table := rating.NewTable[string, elo.Skill](elo.Default())

	snapshot, err := table.Record([]string{"ada", "bob"}, rating.Match{})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, s := range table.Standings() {
		fmt.Printf("%s %.2f\n", s.Key, s.Skill.Rating)
	}

	table.Restore(snapshot)
	fmt.Println(table.Len())
	// Output:
	// ada 1516.00
	// bob 1484.00
	// 0
}
