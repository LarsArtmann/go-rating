package rating_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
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

// readmeLine is one line of a file that takes part in the comparison of the
// README with the examples.
type readmeLine struct {
	text string // the line without the whitespace around it
	line int    // the 1-based number of the line in its file
}

// readmeBlock is one fenced `go` block of README.md, prepared for its comparison
// with the examples.
type readmeBlock struct {
	number     int          // 1-based, among the `go` blocks of the file
	line       int          // the 1-based number of the opening fence
	code       []string     // the lines of the block as written
	statements []readmeLine // the code without its package clause, imports and func main
	output     []readmeLine // the lines of the // Output: comment of the block, else nil
	text       []readmeLine // the lines of the text block that follows directly, else nil
}

// example is one Example function of a test file of the module.
type example struct {
	where  string       // the function and the place of its declaration
	body   []string     // the lines between the braces, trimmed, without the output comment
	output []readmeLine // the lines of the // Output: comment
}

// fenced is one fenced code block of a Markdown file.
type fenced struct {
	lang  string   // the word after the opening backticks
	line  int      // the 1-based number of the opening fence
	end   int      // the 0-based index of the line after the closing fence
	lines []string // the lines between the fences
}

// readReadmeBlocks returns every fenced `go` block of the README of the module.
func readReadmeBlocks(t *testing.T) []readmeBlock {
	t.Helper()

	content, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("read %s: %v", readmePath, err)
	}

	return readmeBlocks(string(content))
}

// readmeBlocks prepares every fenced `go` block of a Markdown text, numbered
// from 1 in the order of the file.
func readmeBlocks(text string) []readmeBlock {
	lines := strings.Split(text, "\n")
	fences := splitFenced(lines)

	var blocks []readmeBlock

	for i, block := range fences {
		if block.lang == "go" {
			text := followingText(fences, i, lines)
			blocks = append(blocks, newReadmeBlock(len(blocks)+1, block, text))
		}
	}

	return blocks
}

// followingText returns the lines of the `text` block that follows the i-th
// fenced block directly, with nothing but blank lines in between, or nil.
func followingText(fences []fenced, i int, lines []string) []readmeLine {
	next := i + 1
	if next >= len(fences) || fences[next].lang != "text" || fences[i].end >= fences[next].line {
		return nil
	}

	for _, between := range lines[fences[i].end : fences[next].line-1] {
		if strings.TrimSpace(between) != "" {
			return nil
		}
	}

	return trimBlank(toReadmeLines(fences[next].lines, fences[next].line+1))
}

// newReadmeBlock prepares one fenced `go` block for the comparison.
func newReadmeBlock(number int, block fenced, text []readmeLine) readmeBlock {
	code, output := splitOutput(toReadmeLines(block.lines, block.line+1))

	return readmeBlock{
		number:     number,
		line:       block.line,
		code:       block.lines,
		statements: stripProgram(code),
		output:     output,
		text:       text,
	}
}

// splitOutput separates the // Output: comment at the end of a README `go`
// block from the code before it: the comment is the output the block shows,
// not one of its statements.
func splitOutput(lines []readmeLine) ([]readmeLine, []readmeLine) {
	for i, line := range lines {
		if isOutputText(line.text) {
			return lines[:i], uncomment(lines[i:])
		}
	}

	return lines, nil
}

// stripProgram drops what an example does not repeat: the package clause, the
// import block and the frame of a program. The blank lines around what is left
// go too.
func stripProgram(lines []readmeLine) []readmeLine {
	var kept []readmeLine

	inMain := false

	i := 0
	for i < len(lines) {
		line := lines[i].text
		switch {
		case line == "import (":
			i = indexLine(lines, i, ")")
		case strings.HasPrefix(line, "package "), strings.HasPrefix(line, "import "):
		case line == "func main() {":
			inMain = true
		default:
			kept = append(kept, lines[i])
		}

		i++
	}

	if inMain && len(kept) > 0 && kept[len(kept)-1].text == "}" {
		kept = kept[:len(kept)-1]
	}

	return trimBlank(kept)
}

// indexLine returns the index of the first line from `from` on whose text is
// want, or the number of lines when there is none.
func indexLine(lines []readmeLine, from int, want string) int {
	for i := from; i < len(lines); i++ {
		if lines[i].text == want {
			return i
		}
	}

	return len(lines)
}

// splitFenced returns every fenced code block of the lines of a Markdown file,
// in order.
func splitFenced(lines []string) []fenced {
	var fences []fenced

	i := 0
	for i < len(lines) {
		if !strings.HasPrefix(lines[i], fence) {
			i++

			continue
		}

		block := fenced{lang: strings.TrimSpace(strings.TrimPrefix(lines[i], fence)), line: i + 1}
		for i++; i < len(lines) && !strings.HasPrefix(lines[i], fence); i++ {
			block.lines = append(block.lines, lines[i])
		}

		block.end = i + 1
		fences = append(fences, block)
		i++
	}

	return fences
}

// collectExamples returns every Example function of every *_test.go file under
// the root of the module, in the order of the directories and the files.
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

// parseExamples returns the Example functions of one test file.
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

	source := strings.Split(string(content), "\n")

	var examples []example

	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && isExample(fn) {
			examples = append(examples, newExample(fset, source, file.Comments, fn, path))
		}
	}

	return examples
}

// isExample reports whether the declaration is an Example function as go/doc
// reads it: a function without receiver that is named Example, or Example
// followed by an upper-case letter or an underscore.
func isExample(decl *ast.FuncDecl) bool {
	name := decl.Name.Name
	if decl.Recv != nil || decl.Body == nil || !strings.HasPrefix(name, "Example") {
		return false
	}

	if name == "Example" {
		return true
	}

	next, _ := utf8.DecodeRuneInString(name[len("Example"):])

	return !unicode.IsLower(next)
}

// newExample reads one Example function out of the lines of its file.
func newExample(
	fset *token.FileSet,
	source []string,
	comments []*ast.CommentGroup,
	fn *ast.FuncDecl,
	path string,
) example {
	body := fn.Body
	open, last := fset.Position(body.Lbrace).Line, fset.Position(body.Rbrace).Line-1

	group := outputComment(comments, body)
	if group != nil {
		last = fset.Position(group.Pos()).Line - 1
	}

	return example{
		where:  whereOf(fset, fn, path),
		body:   trimLines(source[open:max(open, last)]),
		output: outputLines(fset, group),
	}
}

// whereOf names the function and the place of its declaration.
func whereOf(fset *token.FileSet, fn *ast.FuncDecl, path string) string {
	file := strings.TrimPrefix(path, moduleRoot+"/")

	return fmt.Sprintf("%s (%s:%d)", fn.Name.Name, file, fset.Position(fn.Pos()).Line)
}

// outputLines returns the lines of the output comment of an example, or nil
// when the example has none.
func outputLines(fset *token.FileSet, group *ast.CommentGroup) []readmeLine {
	if group == nil {
		return nil
	}

	return uncomment(toReadmeLines(commentTexts(group), fset.Position(group.Pos()).Line))
}

// outputComment returns the // Output: comment of an example, which go/doc
// takes to be the last comment of its body, or nil when there is none.
func outputComment(comments []*ast.CommentGroup, body *ast.BlockStmt) *ast.CommentGroup {
	var last *ast.CommentGroup

	for _, group := range comments {
		if group.Pos() > body.Lbrace && group.End() < body.Rbrace {
			last = group
		}
	}

	if last != nil && !isOutputText(commentTexts(last)[0]) {
		return nil
	}

	return last
}

// commentTexts returns the text of every comment of a group.
func commentTexts(group *ast.CommentGroup) []string {
	texts := make([]string, 0, len(group.List))
	for _, comment := range group.List {
		texts = append(texts, comment.Text)
	}

	return texts
}

// uncomment turns the lines of an output comment into the output it expects:
// the slashes go, so does the Output: prefix of the first line, and that line
// itself when it holds nothing else.
func uncomment(lines []readmeLine) []readmeLine {
	texts := slices.Clone(lines)
	texts[0].text = strings.TrimSpace(commentBody(texts[0].text)[len(outputPrefix):])

	for i := 1; i < len(texts); i++ {
		texts[i].text = commentBody(texts[i].text)
	}

	if texts[0].text == "" {
		texts = texts[1:]
	}

	return texts
}

// commentBody returns the text of a comment line without its slashes and the
// whitespace around it.
func commentBody(comment string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(comment), "//"))
}

// isOutputText reports whether a comment line opens an output comment: the
// case of the prefix does not matter to go/doc, so it does not matter here.
func isOutputText(comment string) bool {
	text := commentBody(comment)

	return len(text) >= len(outputPrefix) && strings.EqualFold(text[:len(outputPrefix)], outputPrefix)
}

// toReadmeLines trims the lines and numbers them from first on.
func toReadmeLines(lines []string, first int) []readmeLine {
	numbered := make([]readmeLine, 0, len(lines))
	for i, line := range lines {
		numbered = append(numbered, readmeLine{text: strings.TrimSpace(line), line: first + i})
	}

	return numbered
}

// texts returns the text of the lines, without their numbers.
func texts(lines []readmeLine) []string {
	plain := make([]string, 0, len(lines))
	for _, line := range lines {
		plain = append(plain, line.text)
	}

	return plain
}

// trimLines returns a trimmed copy of the lines.
func trimLines(lines []string) []string {
	trimmed := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed = append(trimmed, strings.TrimSpace(line))
	}

	return trimmed
}

// trimBlank drops the blank lines at both ends of the lines.
func trimBlank(lines []readmeLine) []readmeLine {
	first, last := 0, len(lines)
	for first < last && lines[first].text == "" {
		first++
	}

	for last > first && lines[last-1].text == "" {
		last--
	}

	return lines[first:last]
}
