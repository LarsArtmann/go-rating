package rating_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

const (
	// readmeRule is what the message of a drift tells the reader to do.
	readmeRule = "Change the README and the example together."
	// userModule is the module path line the go.mod snippet of the README shows.
	userModule = "module example.com/yourapp"
	// goRatingModule is what the go.mod snippet of the README has to mention.
	goRatingModule = "github.com/larsartmann/go-rating"
	// otherModule is a module path line no rule of the README accepts.
	otherModule = "module example.com/other"
)

// TestReadmeSnippetsMatchExamples keeps the rule of AGENTS.md that the Go
// snippets of README.md are taken from the runnable examples in the tests: the
// statements of every fenced `go` block are one contiguous run of the lines of
// an Example function, and the output the block shows is the // Output: comment
// of an example with those lines.
func TestReadmeSnippetsMatchExamples(t *testing.T) {
	t.Parallel()

	examples := collectExamples(t)
	for _, block := range readReadmeBlocks(t) {
		if problem := block.check(examples); problem != "" {
			t.Errorf("README.md go block %d (README.md:%d): %s", block.number, block.line, problem)
		}
	}
}

// TestReadmeCheckRejectsDrift is the negative control of
// TestReadmeSnippetsMatchExamples: a README block that an example pins has to
// be rejected as soon as one of its numbers differs.
func TestReadmeCheckRejectsDrift(t *testing.T) {
	t.Parallel()

	examples := collectExamples(t)
	for _, tc := range driftCases(t, examples) {
		if problem := tc.block.check(examples); problem == "" {
			t.Errorf("README.md go block %d was accepted with %s, so the check cannot fail", tc.block.number, tc.drift)
		}
	}
}

// driftCase is a README block with one of its lines changed, so that no example
// repeats it any more.
type driftCase struct {
	drift string
	block *readmeBlock
}

// driftCases builds the cases of every README block that an example pins. A
// block that no example pins is reported here, since it has nothing to drift
// from, and by TestReadmeSnippetsMatchExamples with the reason.
func driftCases(t *testing.T, examples []example) []driftCase {
	t.Helper()

	var cases []driftCase
	for _, block := range readReadmeBlocks(t) {
		if problem := block.check(examples); problem != "" {
			t.Errorf("README.md go block %d has no drift case because no example pins it: %s", block.number, problem)

			continue
		}

		cases = append(cases, driftCasesOf(block)...)
	}

	return cases
}

// driftCasesOf returns the cases of one pinned README block: the go.mod snippet
// gets another module path, a snippet of Go a changed statement and, where it
// shows an output, a changed output.
func driftCasesOf(block readmeBlock) []driftCase {
	if !parsesAsStatements(texts(block.statements)) {
		return []driftCase{{drift: "another module path", block: withOtherModule(block)}}
	}

	statement := block
	statement.statements = changeNumber(block.statements)
	cases := []driftCase{{drift: "a changed statement", block: &statement}}

	if block.output != nil {
		comment := block
		comment.output = changeNumber(block.output)
		cases = append(cases, driftCase{drift: "a changed output comment", block: &comment})
	}

	if block.text != nil {
		text := block
		text.text = changeNumber(block.text)
		cases = append(cases, driftCase{drift: "a changed output block", block: &text})
	}

	return cases
}

// withOtherModule returns a copy of the go.mod block whose module path line
// is another one.
func withOtherModule(block readmeBlock) *readmeBlock {
	at := slices.Index(block.code, userModule)
	lines := slices.Replace(slices.Clone(block.code), at, at+1, otherModule)
	changed := newReadmeBlock(block.number, fenced{lang: "go", line: block.line, lines: lines}, block.text)

	return &changed
}

// changeNumber returns a copy of the lines in which the first digit is another
// digit, or with a line added when no line holds a digit.
func changeNumber(lines []readmeLine) []readmeLine {
	changed := slices.Clone(lines)
	for i, line := range changed {
		if j := strings.IndexFunc(line.text, unicode.IsDigit); j >= 0 {
			changed[i].text = line.text[:j] + otherDigit(line.text[j]) + line.text[j+1:]

			return changed
		}
	}

	return append(changed, readmeLine{text: "drift", line: changed[len(changed)-1].line})
}

// otherDigit returns a digit that differs from the one given.
func otherDigit(digit byte) string {
	if digit == '7' {
		return "8"
	}

	return "7"
}

// check returns an empty string when an example pins the block, and the reason
// it does not otherwise.
func (b *readmeBlock) check(examples []example) string {
	if !parsesAsStatements(texts(b.statements)) {
		return b.checkGoMod()
	}

	pinned := b.pinnedBy(examples)
	if len(pinned) == 0 {
		return b.unmatched(examples)
	}

	for _, found := range pinned {
		if sameLines(examples[found].output, b.output) && sameLines(examples[found].output, b.text) {
			return ""
		}
	}

	return b.outputDiffers(&examples[pinned[0]])
}

// checkGoMod checks the block that holds no Go statement, which is read as a
// go.mod snippet: it must show the module path the README promises and mention
// this module.
func (b *readmeBlock) checkGoMod() string {
	lines := trimLines(b.code)
	if slices.Contains(lines, userModule) && mentions(lines, goRatingModule) {
		return ""
	}

	return fmt.Sprintf("the block holds no Go statement, so it is read as a go.mod snippet: "+
		"it must have the line `%s` and mention `%s`, but its lines are %q. %s",
		userModule, goRatingModule, lines, readmeRule)
}

// mentions reports whether one of the lines contains the text.
func mentions(lines []string, text string) bool {
	return slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, text) })
}

// pinnedBy returns the indexes of the examples whose lines contain the
// statements of the block as one contiguous run.
func (b *readmeBlock) pinnedBy(examples []example) []int {
	var pinned []int
	for i, found := range examples {
		if containsRun(found.body, b.statements) {
			pinned = append(pinned, i)
		}
	}

	return pinned
}

// unmatched explains that no example contains the lines of the block.
func (b *readmeBlock) unmatched(examples []example) string {
	line := b.statements[firstUnmatched(examples, b.statements)]

	return fmt.Sprintf("no example contains its lines in this order: the first line without a match "+
		"is README.md:%d, %s. %s", line.line, describe(line), readmeRule)
}

// describe names a line of the README the way a reader finds it.
func describe(line readmeLine) string {
	if line.text == "" {
		return "the blank line"
	}

	return strconv.Quote(line.text)
}

// outputDiffers explains why the example, which has the lines of the block,
// does not print the output the block shows.
func (b *readmeBlock) outputDiffers(found *example) string {
	for _, shown := range [][]readmeLine{b.output, b.text} {
		if !sameLines(found.output, shown) {
			return fmt.Sprintf("its lines are those of %s, but the output it shows is not the // Output: "+
				"comment of that example: %s. %s", found.where, firstDifference(shown, found.output, b.line), readmeRule)
		}
	}

	return ""
}

// difference is the first line at which an output the README shows differs
// from what an example prints.
type difference struct {
	line    int    // the 1-based number of the README line
	shown   string // what the README shows there, or nothing
	printed string // what the example prints at the same place, or nothing
}

// String renders the difference for the message of a drift.
func (d difference) String() string {
	return fmt.Sprintf("README.md:%d shows %s where the example prints %s", d.line, d.shown, d.printed)
}

// firstDifference returns the first line at which the output the README shows
// differs from what the example prints; a missing line reads as nothing.
func firstDifference(shown, printed []readmeLine, block int) difference {
	for i := range max(len(shown), len(printed)) {
		switch {
		case i >= len(shown):
			return difference{line: shown[len(shown)-1].line + 1, shown: "nothing", printed: quoted(printed[i].text)}
		case i >= len(printed):
			return difference{line: shown[i].line, shown: quoted(shown[i].text), printed: "nothing"}
		case shown[i].text != printed[i].text:
			return difference{line: shown[i].line, shown: quoted(shown[i].text), printed: quoted(printed[i].text)}
		}
	}

	return difference{line: block}
}

// quoted returns the text between backticks, as the README writes code.
func quoted(text string) string {
	return "`" + text + "`"
}

// parsesAsStatements reports whether the lines read as the statements of a
// function body, which the lines of a go.mod snippet do not.
func parsesAsStatements(lines []string) bool {
	if len(lines) == 0 {
		return false
	}

	source := "package snippet\n\nfunc _() {\n" + strings.Join(lines, "\n") + "\n}\n"
	_, err := parser.ParseFile(token.NewFileSet(), "snippet.go", source, parser.SkipObjectResolution)

	return err == nil
}

// containsRun reports whether want appears in have as one contiguous run of
// equal lines, in order.
func containsRun(have []string, want []readmeLine) bool {
	for start := range max(len(have)-len(want)+1, 0) {
		if equalRun(have[start:start+len(want)], want) {
			return true
		}
	}

	return len(want) == 0
}

// equalRun reports whether the two line lists are equal, line by line.
func equalRun(have []string, want []readmeLine) bool {
	for i, line := range want {
		if have[i] != line.text {
			return false
		}
	}

	return true
}

// sameLines reports whether the output of an example is the output the README
// shows, or the README shows none.
func sameLines(printed, shown []readmeLine) bool {
	if shown == nil {
		return true
	}

	return equalRun(texts(printed), shown)
}

// firstUnmatched returns the index of the first line of want that ends the
// longest prefix of want that no example contains as a contiguous run.
func firstUnmatched(examples []example, want []readmeLine) int {
	for i := range len(want) {
		prefix := want[:i+1]
		if !slices.ContainsFunc(examples, func(found example) bool { return containsRun(found.body, prefix) }) {
			return i
		}
	}

	return max(len(want)-1, 0)
}
