package architecture

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// modulePath is the import prefix that every package of the module shares.
const modulePath = "github.com/larsartmann/go-rating/"

// helpers is the layer of the packages that import nothing of the module.
const helpers = 0

// layer is one step of the module: its packages import the layers below and,
// where siblings is set, their own layer.
type layer struct {
	name     string
	siblings bool
	packages []string
}

// layers lists the packages of the module from the helpers up to the
// algorithms. An algorithm never imports another algorithm.
var layers = []layer{
	{name: "helpers", siblings: true, packages: []string{"internal/mathx", "internal/errorcontext"}},
	{name: "contract", packages: []string{"rating"}},
	{name: "mechanisms", siblings: true, packages: []string{"internal/duel", "internal/fit", "ratingtest"}},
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
	},
}

// testSupport lists the packages that only tests import. They import the
// helpers and nothing else of the module.
var testSupport = []string{"internal/architecture", "internal/errcontract"}

// TestImportsRunDownward reads every import of the module and fails for one
// the layers forbid. The controls that feed planted imports to the rules stand
// in layers_controls_test.go.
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

// violations reports every import of the module that the layers forbid.
func violations(edges []edge) []string {
	var found []string

	for _, current := range edges {
		if reason, allowed := forbidden(current); !allowed {
			found = append(found, current.file+" imports "+modulePath+current.to+": "+reason)
		}
	}

	return found
}

// forbidden decides whether the layers forbid one import, and says why.
func forbidden(current edge) (reason string, allowed bool) {
	switch {
	case current.test:
		return "", true
	case slices.Contains(testSupport, current.to):
		return "a production file imports test support", false
	case slices.Contains(testSupport, current.from):
		return testSupportRule(current.to)
	default:
		return layerRule(current.from, current.to)
	}
}

// testSupportRule allows a test-support package the helpers and nothing else.
func testSupportRule(to string) (reason string, allowed bool) {
	if number, known := layerOf(to); known && number == helpers {
		return "", true
	}

	return "test support imports the helpers only", false
}

// layerRule allows an import of a lower layer, and of the same layer where the
// table says so.
func layerRule(from, to string) (reason string, allowed bool) {
	source, known := layerOf(from)
	if !known {
		return from + " is in no layer", false
	}

	target, known := layerOf(to)
	if !known {
		return to + " is in no layer", false
	}

	if target < source || (target == source && layers[source].siblings) {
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
