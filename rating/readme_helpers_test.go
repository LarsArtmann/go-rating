package rating_test

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// moduleRoot is the root of the module, seen from the directory of this package.
	moduleRoot = ".."
	// readmePath is the README of the module, seen from the directory of this package.
	readmePath = moduleRoot + "/README.md"
	// fence opens and closes a fenced code block of the README.
	fence = "```"
	// outputPrefix opens the comment that holds the output an example asserts.
	outputPrefix = "Output:"
)

// readmeBlock is one fenced `go` block of README.md, prepared for the comparison.
type readmeBlock struct {
	number     int      // 1-based, among the `go` blocks of the file
	line       int      // the 1-based README line of the opening fence
	code       []string // the lines of the block, trimmed
	statements []string // the code without its package clause, imports and func main
	output     []string // the lines of the // Output: comment of the block, else nil
	text       []string // the lines of the text block that follows directly, else nil
}

// example is one Example function of a test file of the module.
type example struct {
	where  string   // the function and the place of its declaration
	body   []string // the lines between the braces, trimmed
	output []string // the lines of the // Output: comment, or nil
}

// fenced is one fenced code block of a Markdown file.
type fenced struct {
	lang  string   // the word after the opening backticks
	line  int      // the 1-based number of the opening fence
	end   int      // the 0-based index of the line after the closing fence
	lines []string // the lines between the fences
}

// readReadmeBlocks returns every fenced `go` block of the README of the module,
// numbered from 1 in the order of the file.
func readReadmeBlocks(t *testing.T) []readmeBlock {
	t.Helper()

	content, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("read %s: %v", readmePath, err)
	}

	lines := strings.Split(string(content), "\n")
	fences := splitFenced(lines)

	var blocks []readmeBlock

	for i, block := range fences {
		if block.lang != "go" {
			continue
		}

		prepared := newReadmeBlock(len(blocks)+1, block)
		if text := followingText(fences, i, lines); text != nil {
			prepared.text = trimBlank(trimLines(text.lines))
		}

		blocks = append(blocks, prepared)
	}

	return blocks
}

// followingText returns the `text` block that follows the i-th fenced block
// directly, with nothing but blank lines in between, or nil.
func followingText(fences []fenced, i int, lines []string) *fenced {
	next := i + 1
	if next >= len(fences) || fences[next].lang != "text" || fences[i].end >= fences[next].line {
		return nil
	}

	for _, between := range lines[fences[i].end : fences[next].line-1] {
		if strings.TrimSpace(between) != "" {
			return nil
		}
	}

	return &fences[next]
}

// newReadmeBlock prepares one fenced `go` block: the // Output: comment at its
// end is the output it shows, the rest its statements.
func newReadmeBlock(number int, block fenced) readmeBlock {
	code := trimLines(block.lines)
	statements, output := splitOutput(code)

	return readmeBlock{
		number:     number,
		line:       block.line,
		code:       code,
		statements: stripProgram(statements),
		output:     output,
	}
}

func splitOutput(lines []string) ([]string, []string) {
	if i := slices.IndexFunc(lines, isOutputText); i >= 0 {
		return lines[:i], uncomment(lines[i:])
	}

	return lines, nil
}

// uncomment returns the output that the // Output: comment states.
func uncomment(lines []string) []string {
	output := []string{strings.TrimPrefix(commentBody(lines[0]), outputPrefix)}

	for _, line := range lines[1:] {
		output = append(output, commentBody(line))
	}

	if output[0] == "" {
		output = output[1:]
	}

	return output
}

func commentBody(comment string) string {
	return strings.TrimSpace(strings.TrimPrefix(comment, "//"))
}

func isOutputText(comment string) bool {
	return strings.HasPrefix(commentBody(comment), outputPrefix)
}

// stripProgram drops what an example does not repeat: the package clause, the
// import block and the frame of a program, then the blank lines around the rest.
func stripProgram(lines []string) []string {
	var kept []string

	inImport, inMain := false, false

	for _, line := range lines {
		switch {
		case inImport:
			inImport = line != ")"
		case line == "import (":
			inImport = true
		case strings.HasPrefix(line, "package "), strings.HasPrefix(line, "import "):
		case line == "func main() {":
			inMain = true
		default:
			kept = append(kept, line)
		}
	}

	if inMain && len(kept) > 0 && kept[len(kept)-1] == "}" {
		kept = kept[:len(kept)-1]
	}

	return trimBlank(kept)
}

func splitFenced(lines []string) []fenced {
	var fences []fenced

	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], fence) {
			continue
		}

		block := fenced{lang: strings.TrimSpace(strings.TrimPrefix(lines[i], fence)), line: i + 1}
		for i++; i < len(lines) && !strings.HasPrefix(lines[i], fence); i++ {
			block.lines = append(block.lines, lines[i])
		}

		block.end = i + 1
		fences = append(fences, block)
	}

	return fences
}

func trimLines(lines []string) []string {
	trimmed := make([]string, 0, len(lines))

	for _, line := range lines {
		trimmed = append(trimmed, strings.TrimSpace(line))
	}

	return trimmed
}

// trimBlank drops the blank lines at both ends of the trimmed lines.
func trimBlank(lines []string) []string {
	first, last := 0, len(lines)
	for first < last && lines[first] == "" {
		first++
	}

	for last > first && lines[last-1] == "" {
		last--
	}

	return lines[first:last]
}

// collectExamples returns every Example function of every *_test.go file under
// the root of the module, as go/doc reads them: the output of each is the
// comment go test asserts.
func collectExamples(t *testing.T) []example {
	t.Helper()

	files := testFiles(t, moduleRoot)
	examples := make([]example, 0, len(files))

	for _, path := range files {
		examples = append(examples, parseExamples(t, path)...)
	}

	if len(examples) == 0 {
		t.Fatalf("no Example function under %s", moduleRoot)
	}

	return examples
}

// testFiles returns every *_test.go file under dir, in order. A directory whose
// name starts with a dot, such as .git, holds no test and is skipped.
func testFiles(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}

	var files []string

	for _, entry := range entries {
		name := entry.Name()
		switch {
		case entry.IsDir() && !strings.HasPrefix(name, "."):
			files = append(files, testFiles(t, filepath.Join(dir, name))...)
		case !entry.IsDir() && strings.HasSuffix(name, "_test.go"):
			files = append(files, filepath.Join(dir, name))
		}
	}

	return files
}

func parseExamples(t *testing.T, path string) []example {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, path, content, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return examplesIn(fset, file, strings.Split(string(content), "\n"), path)
}

// examplesIn returns the Example functions of a parsed test file with the lines
// of their bodies and the output go/doc reads from their comment.
func examplesIn(fset *token.FileSet, file *ast.File, source []string, path string) []example {
	outputs := outputsOf(file)
	examples := make([]example, 0, len(outputs))
	testFile := strings.TrimPrefix(path, moduleRoot+"/")

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		if output, found := outputs[fn.Name.Name]; found {
			open := fset.Position(fn.Body.Lbrace).Line
			last := max(open, fset.Position(fn.Body.Rbrace).Line-1)
			place := fmt.Sprintf("%s (%s:%d)", fn.Name.Name, testFile, fset.Position(fn.Pos()).Line)
			examples = append(examples, example{where: place, body: trimLines(source[open:last]), output: output})
		}
	}

	return examples
}

// outputsOf returns the output lines of every Example function go/doc finds in
// the file, by function name.
func outputsOf(file *ast.File) map[string][]string {
	outputs := make(map[string][]string)

	for _, one := range doc.Examples(file) {
		if trimmed := strings.TrimSpace(one.Output); trimmed != "" {
			outputs["Example"+one.Name] = strings.Split(trimmed, "\n")
		} else {
			outputs["Example"+one.Name] = nil
		}
	}

	return outputs
}
