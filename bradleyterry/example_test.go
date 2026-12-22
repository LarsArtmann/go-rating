package bradleyterry_test

import (
	"fmt"

	"github.com/larsartmann/go-rating/bradleyterry"
)

// ExampleFit fits the abilities of two competitors over three wins and one
// loss, and prints them.
func ExampleFit() {
	data := bradleyterry.NewDataset[string]()
	for range 3 {
		data.Add("sweden", "denmark")
	}

	data.Add("denmark", "sweden")
	skills, _ := bradleyterry.Fit(data)

	fmt.Printf("sweden %.4f\ndenmark %.4f\n", skills["sweden"].Ability, skills["denmark"].Ability)
	// Output:
	// sweden 0.5493
	// denmark -0.5493
}
