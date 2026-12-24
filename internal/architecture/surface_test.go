package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestPublicSurfaceMatchesOracle lists every exported declaration of each
// public package and requires the oracle to name the same lines in the same
// order, so the surface of the library changes only when the oracle changes
// with it.
func TestPublicSurfaceMatchesOracle(t *testing.T) {
	t.Parallel()

	for _, group := range []map[string][]string{contractSurface, onlineSurface, batchSurface} {
		for dir, want := range group {
			t.Run(dir, func(t *testing.T) {
				t.Parallel()

				got, err := surface(filepath.Join("..", "..", dir))
				if err != nil {
					t.Fatalf("reading the surface of %s: %v", dir, err)
				}

				for _, difference := range surfaceDiff(got, want) {
					t.Errorf("%s: %s", dir, difference)
				}

				t.Logf("%s: %d public symbols", dir, len(got))
			})
		}
	}
}

// TestOracleListsEveryPublicPackage requires every package outside internal/
// to have an oracle, so a new public package cannot be added without one.
func TestOracleListsEveryPublicPackage(t *testing.T) {
	t.Parallel()

	if got := publicPackages(); !slices.Equal(got, oraclePackages()) {
		t.Errorf("the public packages are %v, the oracle lists %v", got, oraclePackages())
	}
}

// surface lists every exported declaration of a package directory, one line
// each, in file order and declaration order.
func surface(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	set := token.NewFileSet()

	var lines []string

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(set, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, err
		}

		lines = append(lines, declarationLines(file)...)
	}

	return lines, nil
}

// surfaceDiff describes how a listed surface differs from its oracle: a line
// the package exports and the oracle lacks, a line the oracle names and the
// package lacks, or a change of order.
func surfaceDiff(got, want []string) []string {
	var differences []string

	for _, line := range got {
		if !slices.Contains(want, line) {
			differences = append(differences, "the package exports a line the oracle lacks: "+strconv.Quote(line)+",")
		}
	}

	for _, line := range want {
		if !slices.Contains(got, line) {
			differences = append(differences, "the oracle names a line the package lacks: "+strconv.Quote(line))
		}
	}

	if len(differences) == 0 && !slices.Equal(got, want) {
		differences = append(differences, orderChange(got, want))
	}

	return differences
}

// orderChange names the first line at which two lists of the same lines
// differ in order.
func orderChange(got, want []string) string {
	for number, line := range got {
		if line != want[number] {
			return "the order changed at line " + strconv.Itoa(number+1) + ": the package has " +
				strconv.Quote(line) + ", the oracle says " + strconv.Quote(want[number])
		}
	}

	return "the order changed"
}

// publicPackages returns the packages of the layer table outside internal/.
func publicPackages() []string {
	var found []string

	for _, current := range layers {
		for _, dir := range current.packages {
			if !strings.HasPrefix(dir, "internal/") {
				found = append(found, dir)
			}
		}
	}

	slices.Sort(found)

	return found
}

// oraclePackages returns the packages that have an oracle.
func oraclePackages() []string {
	var found []string

	for _, group := range []map[string][]string{contractSurface, onlineSurface, batchSurface} {
		for dir := range group {
			found = append(found, dir)
		}
	}

	slices.Sort(found)

	return found
}
