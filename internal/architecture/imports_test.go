package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// edge is one import of a package of the module: the directory that imports,
// the directory it imports, the file with its line, and whether that file is
// a test.
type edge struct {
	from string
	to   string
	file string
	line int
	test bool
}

// tree is what one scan of the module found: its root, every directory that
// holds production code, and every import of a package of the module.
type tree struct {
	root     string
	packages []string
	edges    []edge
	seen     map[string]bool
}

// TestEveryPackageDeclaresItsLayer requires the layer table and the tree to
// name the same packages, so a new package declares its layer in its change
// and a removed package leaves the table.
func TestEveryPackageDeclaresItsLayer(t *testing.T) {
	t.Parallel()

	scanned, err := scan(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("reading the packages of the module: %v", err)
	}

	for _, dir := range unshared(scanned.packages, listedPackages()) {
		if slices.Contains(scanned.packages, dir) {
			t.Errorf("%s holds production code and is in no layer: declare it in the table of this package", dir)

			continue
		}

		t.Errorf("%s is listed in a layer and holds no production code: remove it from the table", dir)
	}
}

// plantedTree is the small tree of the scan control: each path holds one Go
// file that imports the package of the module it names, whatever its suffix.
var plantedTree = map[string]string{
	"rating/a.go":          "internal/mathx",
	"rating/a_test.go":     "elo",
	".hidden/x.go":         "elo",
	"vendor/y.go":          "elo",
	"testdata/z.go":        "elo",
	"docs/notgo.txt":       "elo",
	"internal/fit/fit.go":  "rating",
	"internal/fit/fit.txt": "elo",
}

// plantedScan is what the scan of that tree must find: the two production
// imports, the one test import, and the two directories with production code.
var plantedScan = tree{
	packages: []string{"internal/fit", "rating"},
	edges: []edge{
		{from: "internal/fit", to: "rating", file: "internal/fit/fit.go", line: 3, test: false},
		{from: "rating", to: "internal/mathx", file: "rating/a.go", line: 3, test: false},
		{from: "rating", to: "elo", file: "rating/a_test.go", line: 3, test: true},
	},
}

// TestScanReadsTestsAndSkipsHiddenDirectories builds the planted tree and
// requires the scan to see its production and test imports, and nothing of a
// hidden directory, vendor, testdata or a file that is not Go.
func TestScanReadsTestsAndSkipsHiddenDirectories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	for path, imported := range plantedTree {
		write(t, root, path, imported)
	}

	scanned, err := scan(root)
	if err != nil {
		t.Fatalf("scanning %s: %v", root, err)
	}

	switch {
	case !slices.Equal(scanned.packages, plantedScan.packages):
		t.Errorf("packages = %v, want %v", scanned.packages, plantedScan.packages)
	case !slices.EqualFunc(scanned.edges, plantedScan.edges, equalEdge):
		t.Errorf("edges = %+v, want %+v", scanned.edges, plantedScan.edges)
	}
}

// write puts one Go file that imports a package of the module below root.
func write(t *testing.T, root, path, imported string) {
	t.Helper()

	dir := filepath.Dir(filepath.Join(root, path))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", dir, err)
	}

	source := "package p\n\nimport _ \"" + modulePath + imported + "\"\n"
	if err := os.WriteFile(filepath.Join(root, path), []byte(source), 0o600); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

// equalEdge decides whether two imports of the module are the same.
func equalEdge(left, right edge) bool {
	return left == right
}

// unshared returns the directories that stand in only one of two lists.
func unshared(left, right []string) []string {
	var found []string

	for _, dir := range left {
		if !slices.Contains(right, dir) {
			found = append(found, dir)
		}
	}

	for _, dir := range right {
		if !slices.Contains(left, dir) {
			found = append(found, dir)
		}
	}

	return found
}

// listedPackages returns every package directory of the layer table, sorted.
func listedPackages() []string {
	var found []string

	for _, current := range layers {
		found = append(found, current.packages...)
	}

	slices.Sort(found)

	return found
}

// scan parses every Go file below root, hidden directories, vendor and
// testdata left out, and returns the directories with production code and
// every import of a package of the module.
func scan(root string) (tree, error) {
	scanned := tree{root: root, seen: map[string]bool{}}
	set := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		switch {
		case walkErr != nil:
			return walkErr
		case entry.IsDir() && skipDirectory(root, path, entry.Name()):
			return fs.SkipDir
		case !strings.HasSuffix(entry.Name(), ".go"):
			return nil
		}

		return scanned.add(set, root, path)
	})

	slices.Sort(scanned.packages)

	return scanned, err
}

// add parses one Go file below root and records its imports and, for a
// production file, its directory.
func (scanned *tree) add(set *token.FileSet, root, path string) error {
	found, err := fileImports(set, root, path)
	if err != nil {
		return err
	}

	scanned.edges = append(scanned.edges, found.found...)

	if strings.HasSuffix(path, "_test.go") || scanned.seen[found.dir] {
		return nil
	}

	scanned.seen[found.dir] = true
	scanned.packages = append(scanned.packages, found.dir)

	return nil
}

// skipDirectory decides whether a directory below root holds no Go file to
// parse.
func skipDirectory(root, path, name string) bool {
	return path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata")
}

// imports holds what one file declares: its directory and its imports of
// packages of the module.
type imports struct {
	dir   string
	found []edge
}

// fileImports parses one Go file and returns its directory and every import
// of a package of the module it declares.
func fileImports(set *token.FileSet, root, path string) (imports, error) {
	file, err := parser.ParseFile(set, path, nil, parser.ImportsOnly)
	if err != nil {
		return imports{}, err
	}

	relative, err := filepath.Rel(root, path)
	if err != nil {
		return imports{}, err
	}

	dir := filepath.ToSlash(filepath.Dir(relative))
	found := imports{dir: dir, found: make([]edge, 0, len(file.Imports))}

	for _, imported := range file.Imports {
		single, ok := moduleImport(set, dir, filepath.ToSlash(relative), imported)
		if ok {
			found.found = append(found.found, single)
		}
	}

	return found, nil
}

// moduleImport returns the edge of one import when it names a package of the
// module.
func moduleImport(set *token.FileSet, dir, file string, imported *ast.ImportSpec) (edge, bool) {
	target, err := strconv.Unquote(imported.Path.Value)
	if err != nil || !strings.HasPrefix(target, modulePath) {
		return edge{}, false
	}

	return edge{
		from: dir,
		to:   strings.TrimPrefix(target, modulePath),
		file: file,
		line: set.Position(imported.Pos()).Line,
		test: strings.HasSuffix(file, "_test.go"),
	}, true
}
