package errcontract

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	errorFamilyPath = "github.com/larsartmann/go-error-family"
	// contractFile is the test file of a package that lists its sentinels.
	contractFile = "errors_test.go"
)

// condition matches the part of a code after the dot: lower snake case.
var condition = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// declaration is one exported Err variable as the source declares it.
type declaration struct {
	pkg, name string
	dir       string // the directory of the package that declares it
	at        string // where the source declares it
	declared  string // the type the declaration names, empty for none
	built     string // the constructor the value is built with, empty for anything else
	code      string // the literal code handed to the constructor
}

// TestEverySentinelDeclarationKeepsTheContract parses the production code of
// the module and fails for an exported Err variable that is not declared as
// the error interface, built by a New constructor of go-error-family with a
// literal code made of its package and a lower snake case condition, unique
// in the module, and listed in the errors_test.go of its package.
func TestEverySentinelDeclarationKeepsTheContract(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")

	sentinels, err := readModule(root)
	if err != nil {
		t.Fatalf("reading the module below %s: %v", root, err)
	}

	if len(sentinels) == 0 {
		t.Fatalf("no sentinel declaration found below %s, so the scan does not see the module", root)
	}

	seen := map[string]string{}
	for _, declared := range sentinels {
		checkDeclaration(t, declared, seen)
	}
}

// readModule returns every exported Err declaration of the production code
// below root; hidden directories, vendor and testdata are left out.
func readModule(root string) ([]declaration, error) {
	var found []declaration

	err := walkProductionFiles(root, func(path string, file *ast.File, fset *token.FileSet) error {
		found = append(found, readSentinels(file.Name.Name, filepath.Dir(path), file, fset)...)

		return nil
	})

	return found, err
}

// walkProductionFiles parses every production file below root, leaving hidden
// directories, vendor and testdata out, and hands each one to visit with the
// position set of the walk.
func walkProductionFiles(root string, visit func(path string, file *ast.File, fset *token.FileSet) error) error {
	fset := token.NewFileSet()

	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		name := entry.Name()
		if entry.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata") {
				return fs.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		return visit(path, file, fset)
	})
}

// readSentinels returns the exported Err declarations of one file.
func readSentinels(pkg, dir string, file *ast.File, fset *token.FileSet) []declaration {
	aliases := errorFamilyAliases(file)

	var found []declaration

	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}

		for _, spec := range group.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			found = append(found, readValueSpec(pkg, dir, value, fset, aliases)...)
		}
	}

	return found
}

// readValueSpec returns the exported Err names of one var specification with
// how the source declares and builds each.
func readValueSpec(pkg, dir string, spec *ast.ValueSpec, fset *token.FileSet, aliases map[string]bool) []declaration {
	var found []declaration

	for i, name := range spec.Names {
		if !name.IsExported() || !strings.HasPrefix(name.Name, "Err") {
			continue
		}

		declared := declaration{pkg: pkg, name: name.Name, dir: dir, at: fset.Position(name.Pos()).String()}
		if ident, ok := spec.Type.(*ast.Ident); ok {
			declared.declared = ident.Name
		}

		if i < len(spec.Values) {
			declared.built, declared.code = constructorOf(spec.Values[i], aliases)
		}

		found = append(found, declared)
	}

	return found
}

// constructorOf returns the name of the go-error-family constructor expr
// calls with its literal first argument; anything else returns two empty
// strings, and a constructor without a literal code an empty code.
func constructorOf(expr ast.Expr, aliases map[string]bool) (string, string) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return "", ""
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok || !aliases[pkg.Name] {
		return "", ""
	}

	literal, ok := call.Args[0].(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return sel.Sel.Name, ""
	}

	code, err := strconv.Unquote(literal.Value)
	if err != nil {
		return sel.Sel.Name, ""
	}

	return sel.Sel.Name, code
}

// errorFamilyAliases returns the names a file imports go-error-family under.
func errorFamilyAliases(file *ast.File) map[string]bool {
	aliases := map[string]bool{}

	for _, imported := range file.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil || path != errorFamilyPath {
			continue
		}

		name := filepath.Base(path)
		if imported.Name != nil {
			name = imported.Name.Name
		}

		aliases[name] = true
	}

	return aliases
}

func checkDeclaration(t *testing.T, declared declaration, seen map[string]string) {
	t.Helper()

	if declared.declared != "error" {
		t.Errorf("%s: %s.%s is declared as %q, want the error interface",
			declared.at, declared.pkg, declared.name, declared.declared)
	}

	if !strings.HasPrefix(declared.built, "New") || declared.code == "" {
		t.Errorf("%s: %s.%s is built with %q and the code %q, want a New constructor of %s and a literal code",
			declared.at, declared.pkg, declared.name, declared.built, declared.code, errorFamilyPath)
	}

	pkg, cond, ok := strings.Cut(declared.code, ".")
	if !ok || pkg != declared.pkg || !condition.MatchString(cond) {
		t.Errorf("%s: %s.%s has the code %q, want its package, a dot and a lower snake case condition",
			declared.at, declared.pkg, declared.name, declared.code)
	}

	if other, taken := seen[declared.code]; taken {
		t.Errorf("%s: %s.%s shares the code %q with %s",
			declared.at, declared.pkg, declared.name, declared.code, other)
	}

	seen[declared.code] = declared.pkg + "." + declared.name
	requireListed(t, declared)
}

// requireListed fails t unless the errors_test.go of the package names the
// sentinel, so every sentinel has its contract checked at run time.
func requireListed(t *testing.T, declared declaration) {
	t.Helper()

	listed, err := listedInContract(declared.dir, declared.name)
	if err != nil {
		t.Errorf("%s.%s: reading its %s: %v", declared.pkg, declared.name, contractFile, err)
	} else if !listed {
		t.Errorf("%s: %s.%s is not listed in the %s of its package",
			declared.at, declared.pkg, declared.name, contractFile)
	}
}

// listedInContract reports whether the errors_test.go of dir names identifier.
func listedInContract(dir, identifier string) (bool, error) {
	path := filepath.Join(dir, contractFile)

	source, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	var scan scanner.Scanner

	scan.Init(token.NewFileSet().AddFile(path, -1, len(source)), source, nil, 0)

	for _, tok, literal := scan.Scan(); tok != token.EOF; _, tok, literal = scan.Scan() {
		if tok == token.IDENT && literal == identifier {
			return true, nil
		}
	}

	return false, nil
}
