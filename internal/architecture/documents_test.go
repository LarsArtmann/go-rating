package architecture

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestCitedDocumentPathsExist requires every path that the decision records
// and the plans cite as an inline-code span, and every relative link target
// of those files and of the modularization and review pages, to name a file
// or a directory of the tree, so a moved or renamed document cannot break its
// citations silently. The controls that feed planted citations to the rule
// stand below it.
func TestCitedDocumentPathsExist(t *testing.T) {
	t.Parallel()

	found, err := citedPathViolations(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("reading the cited document paths: %v", err)
	}

	if len(found) > 0 {
		t.Errorf("%d broken citations:\n%s", len(found)-1, strings.Join(found, "\n"))
	}
}

// TestCitedDocumentPathsExistControls requires the gate to report exactly the
// one planted wrong citation of a temporary tree, and none of the good one,
// the numbered one, the foreign one, the struck one or the placeholder one,
// so a rule that stopped matching fails here before it lets a real broken
// citation through.
func TestCitedDocumentPathsExistControls(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	planted := map[string]string{
		"docs/planning/plan.md":    "The plan of record.\n",
		"docs/adr/0001-example.md": "A record of the planted tree.\n",
		"docs/adr/record.md": strings.Join([]string{
			"Good: `docs/planning/plan.md`.",
			"Number: `docs/adr/0001`.",
			"Wrong: `docs/adr/missing.md`.",
			"Struck: ~~`docs/adr/struck.md`~~ stays in the past.",
			"Placeholder: `docs/adr/<name>.md`.",
			"Foreign: `docs/source/other-repo.md` stays out.",
		}, "\n") + "\n",
	}

	for path, content := range planted {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("creating %s: %v", filepath.Dir(full), err)
		}

		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
	}

	found, err := citedPathViolations(root)
	if err != nil {
		t.Fatalf("reading the cited document paths of %s: %v", root, err)
	}

	want := []string{
		"docs/adr/record.md:3: docs/adr/missing.md",
		"1 cited document paths do not exist",
	}

	if !slices.Equal(found, want) {
		t.Errorf("citedPathViolations = %q, want %q", found, want)
	}
}
