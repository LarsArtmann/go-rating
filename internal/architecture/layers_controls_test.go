package architecture

import (
	"slices"
	"strings"
	"testing"
)

// production is one import of a production file, as the rule reads it.
func production(from, to string) edge {
	return edge{from: from, to: to, file: from + "/x.go", line: 3, test: false}
}

// inTest is one import of a test file, as the rule reads it.
func inTest(from, to string) edge {
	return edge{from: from, to: to, file: from + "/x_test.go", line: 3, test: true}
}

// plantedImports feeds the rule known imports: reason is empty where the table
// allows the import, and a part of the message where it forbids it.
var plantedImports = []struct {
	name   string
	edge   edge
	reason string
}{
	{name: "an algorithm imports the contract", edge: production("elo", "rating")},
	{name: "an algorithm imports a mechanism", edge: production("glicko", "internal/duel")},
	{name: "an algorithm imports a helper", edge: production("openskill", "internal/mathx")},
	{name: "the contract imports a helper", edge: production("rating", "internal/errorcontext")},
	{name: "a mechanism imports the contract", edge: production("internal/duel", "rating")},
	{name: "a mechanism imports a helper", edge: production("internal/fit", "internal/mathx")},
	{name: "the suite imports the contract", edge: production("ratingtest", "rating")},
	{name: "the suite imports a helper", edge: production("ratingtest", "internal/mathx")},
	{name: "a test imports an algorithm", edge: inTest("rating", "elo")},
	{name: "test support imports a helper", edge: production("internal/errcontract", "internal/mathx")},
	{name: "a test imports test support", edge: inTest("elo", "internal/errcontract")},
	{name: "a test imports upward", edge: inTest("internal/mathx", "elo")},
	{
		name:   "the contract imports an algorithm",
		edge:   production("rating", "elo"),
		reason: "1 (contract) does not import 3 (algorithms)",
	},
	{
		name:   "the contract imports a mechanism",
		edge:   production("rating", "internal/duel"),
		reason: "1 (contract) does not import 2 (mechanisms)",
	},
	{
		name:   "the contract imports the suite",
		edge:   production("rating", "ratingtest"),
		reason: "1 (contract) does not import 4 (suite)",
	},
	{
		name:   "a helper imports a helper",
		edge:   production("internal/mathx", "internal/errorcontext"),
		reason: "0 (helpers) does not import 0 (helpers)",
	},
	{
		name:   "a helper imports a mechanism",
		edge:   production("internal/mathx", "internal/fit"),
		reason: "0 (helpers) does not import 2 (mechanisms)",
	},
	{
		name:   "a helper imports an algorithm",
		edge:   production("internal/errorcontext", "openskill"),
		reason: "0 (helpers) does not import 3 (algorithms)",
	},
	{
		name:   "a mechanism imports a mechanism",
		edge:   production("internal/duel", "internal/fit"),
		reason: "2 (mechanisms) does not import 2 (mechanisms)",
	},
	{
		name:   "a mechanism imports an algorithm",
		edge:   production("internal/duel", "openskill"),
		reason: "2 (mechanisms) does not import 3 (algorithms)",
	},
	{
		name:   "a mechanism imports the suite",
		edge:   production("internal/duel", "ratingtest"),
		reason: "2 (mechanisms) does not import 4 (suite)",
	},
	{
		name:   "an algorithm imports an algorithm",
		edge:   production("elo", "glicko"),
		reason: "3 (algorithms) does not import 3 (algorithms)",
	},
	{
		name:   "an algorithm imports the suite",
		edge:   production("elo", "ratingtest"),
		reason: "3 (algorithms) does not import 4 (suite)",
	},
	{
		name:   "the suite imports a mechanism",
		edge:   production("ratingtest", "internal/fit"),
		reason: "4 (suite) does not import 2 (mechanisms)",
	},
	{
		name:   "the suite imports an algorithm",
		edge:   production("ratingtest", "trueskill"),
		reason: "4 (suite) does not import 3 (algorithms)",
	},
	{
		name:   "production imports test support",
		edge:   production("rating", "internal/errcontract"),
		reason: "1 (contract) does not import 5 (test support)",
	},
	{
		name:   "test support imports the contract",
		edge:   production("internal/architecture", "rating"),
		reason: "5 (test support) does not import 1 (contract)",
	},
	{
		name:   "an unlisted package imports a helper",
		edge:   production("internal/new", "internal/mathx"),
		reason: "internal/new is in no layer",
	},
	{
		name:   "the contract imports an unlisted package",
		edge:   production("rating", "internal/new"),
		reason: "internal/new is in no layer",
	},
}

// TestLayerRulesCatchPlantedImports requires a violation for every forbidden
// import and none for every allowed one, so a rule that stopped matching
// fails here before it lets a real import through.
func TestLayerRulesCatchPlantedImports(t *testing.T) {
	t.Parallel()

	for _, tt := range plantedImports {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			reason, allowed := forbidden(tt.edge)

			switch {
			case allowed != (tt.reason == ""):
				t.Errorf("forbidden(%+v) allowed %v, want the other answer", tt.edge, allowed)
			case !allowed && !strings.Contains(reason, tt.reason):
				t.Errorf("forbidden(%+v) = %q, want it to contain %q", tt.edge, reason, tt.reason)
			}
		})
	}
}

// TestViolationsNameTheFile requires the report of the rule to name the file
// with its line and the import, so a failure says where to look.
func TestViolationsNameTheFile(t *testing.T) {
	t.Parallel()

	got := violations([]edge{production("rating", "elo"), production("elo", "rating")})
	want := []string{
		"rating/x.go:3 imports " + modulePath + "elo: 1 (contract) does not import 3 (algorithms)",
	}

	if !slices.Equal(got, want) {
		t.Errorf("violations = %q, want %q", got, want)
	}
}

// TestTableRunsDownward requires every allowance of the table to name a layer
// below it, so the name of the guard stays true of its table.
func TestTableRunsDownward(t *testing.T) {
	t.Parallel()

	for source, current := range layers {
		for _, target := range current.imports {
			if target >= source {
				t.Errorf("%s may import %s, a layer that is not below it", place(source), place(target))
			}
		}
	}
}

// TestNothingImportsTheSuiteOrTheSupport requires no layer to be allowed the
// suite or the test support, so production code never depends on a test.
func TestNothingImportsTheSuiteOrTheSupport(t *testing.T) {
	t.Parallel()

	for source, current := range layers {
		for _, target := range []int{suite, testSupport} {
			if slices.Contains(current.imports, target) {
				t.Errorf("%s may import %s", place(source), place(target))
			}
		}
	}
}

// TestUnsharedNamesBothSides requires the difference of two lists to name a
// directory that only one of them holds, on either side.
func TestUnsharedNamesBothSides(t *testing.T) {
	t.Parallel()

	got := unshared([]string{"a", "b"}, []string{"b", "c"})
	if want := []string{"a", "c"}; !slices.Equal(got, want) {
		t.Errorf("unshared = %v, want %v", got, want)
	}
}

// knownLayers feeds known directories to the lookup.
var knownLayers = []struct {
	dir    string
	layer  int
	listed bool
}{
	{dir: "internal/mathx", layer: helpers, listed: true},
	{dir: "internal/errorcontext", layer: helpers, listed: true},
	{dir: "internal/matchranks", layer: helpers, listed: true},
	{dir: "rating", layer: contract, listed: true},
	{dir: "internal/duel", layer: mechanisms, listed: true},
	{dir: "internal/fit", layer: mechanisms, listed: true},
	{dir: "whr", layer: algorithms, listed: true},
	{dir: "ratingtest", layer: suite, listed: true},
	{dir: "internal/architecture", layer: testSupport, listed: true},
	{dir: "internal/errcontract", layer: testSupport, listed: true},
	{dir: "internal/new", layer: 0, listed: false},
}

// TestLayerOfKnownPackages requires the layer of every listed directory and
// no layer for one that is not listed.
func TestLayerOfKnownPackages(t *testing.T) {
	t.Parallel()

	for _, tt := range knownLayers {
		number, listed := layerOf(tt.dir)
		if number != tt.layer || listed != tt.listed {
			t.Errorf("layerOf(%q) = %d, %v, want %d, %v", tt.dir, number, listed, tt.layer, tt.listed)
		}
	}
}
