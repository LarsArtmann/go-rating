package errcontract

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ratingModulePath is the import prefix that every package of the module shares.
const ratingModulePath = "github.com/larsartmann/go-rating/"

// algorithmPackages lists the names of the algorithm packages of the module
// that no package under internal may import.
var algorithmPackages = []string{
	"bradleyterry",
	"davidson",
	"elo",
	"glicko",
	"glicko2",
	"openskill",
	"plackettluce",
	"trueskill",
	"whr",
}

// importOf is one import that a production file declares.
type importOf struct {
	file string // the file that declares the import
	path string // the import path
}

// TestInternalImportsNoAlgorithmPackage parses every production file under
// internal and fails for an import of an algorithm package, so a shared
// helper never depends on the algorithm code it serves. A subtest feeds
// known paths to the classifier and requires a forbidden result only for the
// forbidden one.
func TestInternalImportsNoAlgorithmPackage(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..", "internal")

	imports, parsed, err := readInternalImports(root)
	if err != nil {
		t.Fatalf("reading the imports below %s: %v", root, err)
	}

	if parsed == 0 {
		t.Fatalf("no production file parsed below %s, so the scan does not see internal", root)
	}

	for _, found := range imports {
		if !isAlgorithmImport(found.path) {
			continue
		}

		t.Errorf("%s imports the algorithm package %s", found.file, found.path)
	}

	t.Run("the classifier separates a forbidden path from allowed ones", func(t *testing.T) {
		t.Parallel()

		classifyControl(t)
	})
}

// readInternalImports returns every import of the production files below
// root with how many files it parsed; hidden directories, vendor and
// testdata are left out.
func readInternalImports(root string) ([]importOf, int, error) {
	fset := token.NewFileSet()

	var (
		found  []importOf
		parsed int
	)

	err := walkInternalFiles(root, fset, func(path string, file *ast.File) error {
		parsed++

		found = append(found, importsOf(path, file)...)

		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return found, parsed, nil
}

// walkInternalFiles parses every production file below root, leaving hidden
// directories, vendor and testdata out, and hands each one to visit.
func walkInternalFiles(root string, fset *token.FileSet, visit func(path string, file *ast.File) error) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() && skipInternalDir(root, path, entry.Name()) {
			return fs.SkipDir
		}

		if !isProductionFile(entry.Name()) {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		return visit(path, file)
	})
}

// skipInternalDir decides whether a directory below root holds no production
// code to parse.
func skipInternalDir(root, path, name string) bool {
	return path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata")
}

// isProductionFile decides whether a name names a Go file with production
// code.
func isProductionFile(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

// importsOf returns every import that a file declares.
func importsOf(path string, file *ast.File) []importOf {
	var found []importOf

	for _, imported := range file.Imports {
		importPath, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			continue
		}

		found = append(found, importOf{file: path, path: importPath})
	}

	return found
}

// isAlgorithmImport decides whether an import path names an algorithm
// package of the module.
func isAlgorithmImport(path string) bool {
	for _, name := range algorithmPackages {
		if path == ratingModulePath+name {
			return true
		}
	}

	return false
}

// classifyControl feeds a known forbidden path and known allowed paths to
// the classifier and requires a forbidden result for the first only.
func classifyControl(t *testing.T) {
	t.Helper()

	for _, tt := range []struct {
		name    string
		path    string
		forbids bool
	}{
		{name: "an algorithm package of the module", path: ratingModulePath + "elo", forbids: true},
		{name: "the rating package of the module", path: ratingModulePath + "rating", forbids: false},
		{name: "the error family module", path: errorFamilyPath, forbids: false},
		{name: "a standard library package", path: "math", forbids: false},
	} {
		got := isAlgorithmImport(tt.path)
		if got != tt.forbids {
			t.Errorf("%s: isAlgorithmImport(%q) = %v, want %v", tt.name, tt.path, got, tt.forbids)
		}
	}
}
