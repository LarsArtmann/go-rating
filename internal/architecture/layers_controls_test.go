package architecture

import (
	"slices"
	"strings"
	"testing"
)

// production is one import of a production file, as the rules read it.
func production(from, to string) edge {
	return edge{from: from, to: to, file: from + "/x.go", test: false}
}

// inTest is one import of a test file, as the rules read it.
func inTest(from, to string) edge {
	return edge{from: from, to: to, file: from + "/x_test.go", test: true}
}

// plantedImports feeds the rules known imports: reason is empty where the
// rules allow the import, and a part of the message where they forbid it.
var plantedImports = []struct {
	name   string
	edge   edge
	reason string
}{
	{name: "an algorithm imports the contract", edge: production("elo", "rating")},
	{name: "an algorithm imports a mechanism", edge: production("glicko", "internal/duel")},
	{name: "the contract imports a helper", edge: production("rating", "internal/mathx")},
	{name: "a mechanism imports the contract", edge: production("internal/duel", "rating")},
	{name: "a mechanism imports a sibling", edge: production("ratingtest", "internal/fit")},
	{name: "a helper imports a helper", edge: production("internal/mathx", "internal/errorcontext")},
	{name: "test support imports a helper", edge: production("internal/errcontract", "internal/errorcontext")},
	{name: "a test imports an algorithm", edge: inTest("rating", "elo")},
	{name: "a test imports test support", edge: inTest("elo", "internal/errcontract")},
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
		name:   "a helper imports a mechanism",
		edge:   production("internal/mathx", "internal/fit"),
		reason: "0 (helpers) does not import 2 (mechanisms)",
	},
	{
		name:   "a helper imports an algorithm",
		edge:   production("internal/duel", "openskill"),
		reason: "2 (mechanisms) does not import 3 (algorithms)",
	},
	{
		name:   "the suite imports an algorithm",
		edge:   production("ratingtest", "trueskill"),
		reason: "2 (mechanisms) does not import 3 (algorithms)",
	},
	{
		name:   "an algorithm imports an algorithm",
		edge:   production("elo", "glicko"),
		reason: "3 (algorithms) does not import 3 (algorithms)",
	},
	{
		name:   "production imports test support",
		edge:   production("rating", "internal/errcontract"),
		reason: "test support",
	},
	{
		name:   "test support imports the contract",
		edge:   production("internal/architecture", "rating"),
		reason: "helpers only",
	},
	{
		name:   "test support imports an algorithm",
		edge:   production("internal/errcontract", "whr"),
		reason: "helpers only",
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

// TestViolationsNameTheFile requires the report of the rules to name the
// file and the import, so a failure says where to look.
func TestViolationsNameTheFile(t *testing.T) {
	t.Parallel()

	got := violations([]edge{production("rating", "elo"), production("elo", "rating")})
	want := []string{
		"rating/x.go imports " + modulePath + "elo: 1 (contract) does not import 3 (algorithms)",
	}

	if !slices.Equal(got, want) {
		t.Errorf("violations = %q, want %q", got, want)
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
	{dir: "internal/mathx", layer: 0, listed: true},
	{dir: "internal/errorcontext", layer: 0, listed: true},
	{dir: "rating", layer: 1, listed: true},
	{dir: "internal/fit", layer: 2, listed: true},
	{dir: "ratingtest", layer: 2, listed: true},
	{dir: "whr", layer: 3, listed: true},
	{dir: "internal/errcontract", layer: 0, listed: false},
	{dir: "internal/architecture", layer: 0, listed: false},
	{dir: "internal/new", layer: 0, listed: false},
}

// TestLayerOfKnownPackages requires the layer of every listed directory and
// no layer for the packages of the test support and for one that is not
// listed.
func TestLayerOfKnownPackages(t *testing.T) {
	t.Parallel()

	for _, tt := range knownLayers {
		number, listed := layerOf(tt.dir)
		if number != tt.layer || listed != tt.listed {
			t.Errorf("layerOf(%q) = %d, %v, want %d, %v", tt.dir, number, listed, tt.layer, tt.listed)
		}
	}
}
