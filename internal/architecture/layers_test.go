package architecture

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// modulePath is the import prefix that every package of the module shares.
const modulePath = "github.com/larsartmann/go-rating/"

// The layers of the module, from the helpers that import nothing of it up to
// the test support that nothing imports.
const (
	helpers     = 0
	contract    = 1
	mechanisms  = 2
	algorithms  = 3
	suite       = 4
	testSupport = 5
)

// layer is one group of packages with one allowance: each may import every
// layer of imports, and no other.
type layer struct {
	name     string
	packages []string
	imports  []int
}

// layers is the table of the module. Every allowance runs to a lower layer.
// The stack of helpers, contract, mechanisms and algorithms imports the layers
// below it. The suite imports the helpers and the contract alone, so it stays
// independent of every mechanism and of every algorithm, and nothing imports
// it. The test support imports the helpers alone, and nothing imports it.
// No layer imports itself: the helpers stay independent of each other, as the
// mechanisms do, and no algorithm imports another.
var layers = []layer{
	{
		name:     "helpers",
		packages: []string{"internal/mathx", "internal/errorcontext", "internal/matchranks"},
		imports:  nil,
	},
	{name: "contract", packages: []string{"rating"}, imports: []int{helpers}},
	{
		name:     "mechanisms",
		packages: []string{"internal/duel", "internal/fit"},
		imports:  []int{helpers, contract},
	},
	{
		name: "algorithms",
		packages: []string{
			"bradleyterry",
			"davidson",
			"elo",
			"glicko",
			"glicko2",
			"openskill",
			"plackettluce",
			"trueskill",
			"whr",
		},
		imports: []int{helpers, contract, mechanisms},
	},
	{name: "suite", packages: []string{"ratingtest"}, imports: []int{helpers, contract}},
	{
		name:     "test support",
		packages: []string{"internal/architecture", "internal/errcontract"},
		imports:  []int{helpers},
	},
}

// TestImportsRunDownward reads every production import of the module and
// fails for one the table does not allow. The controls that feed planted
// imports to the rule stand in layers_controls_test.go.
func TestImportsRunDownward(t *testing.T) {
	t.Parallel()

	scanned, err := scan(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("reading the imports of the module: %v", err)
	}

	if len(scanned.edges) == 0 {
		t.Fatalf("no import of the module found below %s, so the scan does not see the tree", scanned.root)
	}

	for _, violation := range violations(scanned.edges) {
		t.Error(violation)
	}
}

// violations reports every import of the module that the table forbids.
func violations(edges []edge) []string {
	var found []string

	for _, current := range edges {
		if reason, allowed := forbidden(current); !allowed {
			where := current.file + ":" + strconv.Itoa(current.line)
			found = append(found, where+" imports "+modulePath+current.to+": "+reason)
		}
	}

	return found
}

// forbidden decides whether the table forbids one import, and says why. A
// test file may import anything: Go compiles it into its test binary alone.
func forbidden(current edge) (string, bool) {
	if current.test {
		return "", true
	}

	source, known := layerOf(current.from)
	if !known {
		return current.from + " is in no layer", false
	}

	target, known := layerOf(current.to)
	if !known {
		return current.to + " is in no layer", false
	}

	if slices.Contains(layers[source].imports, target) {
		return "", true
	}

	return place(source) + " does not import " + place(target), false
}

// place names a layer for a message.
func place(number int) string {
	return strconv.Itoa(number) + " (" + layers[number].name + ")"
}

// layerOf returns the layer of a package directory, and whether it is listed.
func layerOf(dir string) (int, bool) {
	for number, current := range layers {
		if slices.Contains(current.packages, dir) {
			return number, true
		}
	}

	return 0, false
}
