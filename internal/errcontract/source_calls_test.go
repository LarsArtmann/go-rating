package errcontract

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// errorContext is how the production code names the package that states what
// is wrong and where.
const errorContext = "errorcontext"

// sentinelPrefix opens the name of every sentinel of the library.
const sentinelPrefix = "Err"

// source is one production file of the module, parsed, with the names it
// gives to go-error-family and the calls of its sentinel declarations.
type source struct {
	path     string
	fset     *token.FileSet
	file     *ast.File
	families map[string]bool
	declared map[*ast.CallExpr]bool
}

// TestEveryErrorCallKeepsItsShape parses the production code of the module
// and fails for a call that breaks the shape of an error: Of and NilOption
// name a sentinel, never the error of a call; In takes the error of a call,
// never a sentinel; and an Error of go-error-family is built only by a
// sentinel declaration, or by internal/errorcontext, which rebuilds one.
func TestEveryErrorCallKeepsItsShape(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	files, calls := 0, 0

	err := walkProductionFiles(root, func(path string, file *ast.File, fset *token.FileSet) error {
		files++
		calls += contextCalls(file)

		for _, violation := range newSource(path, file, fset).callViolations() {
			t.Error(violation)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("reading the production code below %s: %v", root, err)
	}

	if files == 0 || calls == 0 {
		t.Fatalf("the scan saw %d files and %d calls of the error context below %s, so it does not see the module",
			files, calls, root)
	}
}

// newSource holds one parsed production file.
func newSource(path string, file *ast.File, fset *token.FileSet) source {
	return source{
		path:     path,
		fset:     fset,
		file:     file,
		families: errorFamilyAliases(file),
		declared: declaredConstructions(file),
	}
}

// contextCalls counts the calls of the error context package in file: a scan
// that sees none does not see the module.
func contextCalls(file *ast.File) int {
	count := 0

	ast.Inspect(file, func(node ast.Node) bool {
		function, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		imported, ok := function.X.(*ast.Ident)
		if ok && imported.Name == errorContext {
			count++
		}

		return true
	})

	return count
}

// declaredConstructions returns the calls in the var declarations of file:
// the only place a sentinel is built.
func declaredConstructions(file *ast.File) map[*ast.CallExpr]bool {
	declared := map[*ast.CallExpr]bool{}

	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}

		for _, spec := range group.Specs {
			values := spec.(*ast.ValueSpec).Values
			for _, value := range values {
				ast.Inspect(value, func(node ast.Node) bool {
					if call, isCall := node.(*ast.CallExpr); isCall {
						declared[call] = true
					}

					return true
				})
			}
		}
	}

	return declared
}

// callViolations returns every call of the file that breaks the shape of an
// error, with where the call is.
func (scanned source) callViolations() []string {
	var found []string

	ast.Inspect(scanned.file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		if problem := scanned.callProblem(call); problem != "" {
			position := scanned.fset.Position(call.Pos())
			found = append(found, fmt.Sprintf("%s:%d: %s", scanned.path, position.Line, problem))
		}

		return true
	})

	return found
}

// callProblem says what is wrong with how a call builds an error, or nothing.
func (scanned source) callProblem(call *ast.CallExpr) string {
	function, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}

	imported, ok := function.X.(*ast.Ident)
	if !ok {
		return ""
	}

	switch name := imported.Name; {
	case name == errorContext:
		return contextProblem(function.Sel.Name, call.Args[0])
	case scanned.families[name] && buildsError(function.Sel.Name) && !scanned.declared[call] && !scanned.holdsContext():
		return "an Error of go-error-family is built outside a sentinel declaration: declare a sentinel, or use the error context"
	}

	return ""
}

// holdsContext reports whether the file is part of the error context package,
// which rebuilds the errors of the library and may therefore build them.
func (scanned source) holdsContext() bool {
	return strings.Contains(filepath.ToSlash(scanned.path), "/"+errorContext+"/")
}

// contextProblem says what is wrong with the first argument of a call of the
// error context package, or nothing: Of and NilOption name a sentinel, In
// takes the error of a call.
func contextProblem(function string, first ast.Expr) string {
	switch function {
	case "Of", "NilOption":
		return sentinelProblem(function, first)
	case "In":
		return wrappedProblem(first)
	}

	return ""
}

// sentinelProblem says what is wrong with the sentinel a call names: Of
// states what is wrong for a sentinel, so it needs the sentinel itself. The
// error of a call already states what is wrong, and that statement would be
// replaced; In puts a place in front of it instead.
func sentinelProblem(function string, first ast.Expr) string {
	argument, ok := first.(*ast.Ident)
	if !ok {
		if _, isCall := first.(*ast.CallExpr); isCall {
			return fmt.Sprintf("%s must name a sentinel, not build one with a call", function)
		}

		return ""
	}

	switch argument.Name {
	case "err":
		return fmt.Sprintf("%s must name a sentinel, not err, the error of a call: In places that error", function)
	case "nil":
		return fmt.Sprintf("%s must name a sentinel, not nil", function)
	}

	return ""
}

// wrappedProblem says what is wrong with the error an In call takes: In puts
// a place in front of what the error already says, and a sentinel says only
// its condition, so the result would not say what is wrong. Of states that.
func wrappedProblem(first ast.Expr) string {
	identifier := ""

	switch argument := first.(type) {
	case *ast.Ident:
		identifier = argument.Name
	case *ast.SelectorExpr:
		identifier = argument.Sel.Name
	}

	if !strings.HasPrefix(identifier, sentinelPrefix) {
		return ""
	}

	return "In must take the error of a call, not a sentinel: Of states what is wrong for a sentinel"
}

// buildsError reports whether name is a constructor of go-error-family.
func buildsError(name string) bool {
	return strings.HasPrefix(name, "New") || strings.HasPrefix(name, "Wrap")
}
