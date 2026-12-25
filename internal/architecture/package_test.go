package architecture

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestPackageHoldsNoProductionCode keeps this package test support: doc.go,
// its package comment, is the only file that is not a test, so no build
// ships a statement of it.
func TestPackageHoldsNoProductionCode(t *testing.T) {
	t.Parallel()

	found, err := productionFiles(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}

	for _, name := range found {
		t.Errorf("%s is production code in a package of test support: move it, or make it a _test.go file", name)
	}
}

// TestProductionFilesNamesOnlyProductionCode feeds the rule a planted
// directory, so a rule that stopped seeing a production file would fail.
func TestProductionFilesNamesOnlyProductionCode(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	plantDirectory(t, root, map[string]string{
		"doc.go":      "package architecture\n",
		"a_test.go":   "package architecture\n",
		"x.go":        "package architecture\n",
		"notes.txt":   "not Go\n",
		"sub/y.go":    "package sub\n",
		"x_test.txt":  "not Go\n",
		"doc_test.md": "not Go\n",
	})

	found, err := productionFiles(root)
	if err != nil {
		t.Fatalf("reading %s: %v", root, err)
	}

	if want := []string{"x.go"}; !slices.Equal(found, want) {
		t.Errorf("productionFiles(%s) = %v, want %v", root, found, want)
	}
}

// plantDirectory writes files below root, creating the directories they name.
func plantDirectory(t *testing.T, root string, entries map[string]string) {
	t.Helper()

	for path, content := range entries {
		full := filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("creating %s: %v", filepath.Dir(full), err)
		}

		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
	}
}

// productionFiles returns the Go files of a directory that are neither tests
// nor the package comment, in directory order.
func productionFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var found []string

	for _, entry := range entries {
		name := entry.Name()
		isCode := !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")

		if isCode && name != "doc.go" {
			found = append(found, name)
		}
	}

	return found, nil
}
