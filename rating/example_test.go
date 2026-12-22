package rating_test

import (
	"errors"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// Example_errors shows what a rejected match reports: a message that says
// what is wrong and where, a sentinel for errors.Is, and a code and a family
// for a caller that classifies errors through go-error-family.
func Example_errors() {
	err := rating.CheckMatch([]int{1, 1}, rating.Match{Ranks: []int{0}})
	if err == nil {
		fmt.Println("the match is valid")

		return
	}

	fmt.Println(err)
	fmt.Println(errors.Is(err, rating.ErrRankCount))
	fmt.Println(errorfamily.Code(err), errorfamily.Classify(err))
	// Output:
	// [rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one
	// true
	// rating.rank_count rejection
}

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

// ExampleTable records a match between two newcomers and prints the standings
// of the table, which is the quick start of the README.
func ExampleTable() {
	table := rating.NewTable[string, elo.Skill](elo.Default())

	_, err := table.Record([]string{"ada", "bob"}, rating.Match{})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, s := range table.Standings() {
		fmt.Printf("%s %.2f\n", s.Key, s.Skill.Rating)
	}
	// Output:
	// ada 1516.00
	// bob 1484.00
}

// ExampleCheckMatch classifies a rejected match without parsing its message:
// errors.Is finds the sentinel, and go-error-family reads the code and the
// family back.
func ExampleCheckMatch() {
	err := rating.CheckMatch([]int{1, 1}, rating.Match{Ranks: []int{0}})

	sentinel := errors.Is(err, rating.ErrRankCount)
	code, family := errorfamily.Code(err), errorfamily.Classify(err)

	fmt.Println(err)
	fmt.Println(sentinel)
	fmt.Println(code, family)
	// Output:
	// [rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one
	// true
	// rating.rank_count rejection
}
