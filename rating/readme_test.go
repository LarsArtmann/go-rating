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
	// otherModule is a module path line no rule of the README accepts.
	otherModule = "module example.com/other"
	// goRatingModule is what the go.mod snippet of the README has to mention.
	goRatingModule = "github.com/larsartmann/go-rating"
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

// driftCases returns, for every README block that an example pins, the block
// with one of its lines changed. A block that no example pins is reported here,
// since it has nothing to drift from, and by TestReadmeSnippetsMatchExamples
// with the reason.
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
// gets another module path, a block of Go a changed statement, a changed output
// comment and a changed output block.
func driftCasesOf(block readmeBlock) []driftCase {
	if !parsesAsStatements(block.statements) {
		return []driftCase{{drift: "another module path", block: withOtherModule(block)}}
	}

	statement, comment, text := block, block, block
	statement.statements = changeNumber(block.statements)
	comment.output = changeNumber(block.output)
	text.text = changeNumber(block.text)

	return []driftCase{
		{drift: "a changed statement", block: &statement},
		{drift: "a changed output comment", block: &comment},
		{drift: "a changed output block", block: &text},
	}
}

// withOtherModule returns a copy of the go.mod block whose module path line
// is another one.
func withOtherModule(block readmeBlock) *readmeBlock {
	at := slices.Index(block.code, userModule)
	changed := block
	changed.code = slices.Replace(slices.Clone(block.code), at, at+1, otherModule)

	return &changed
}

// changeNumber returns a copy of the lines in which the first digit is another
// digit, or with a line added when no line holds a digit.
func changeNumber(lines []string) []string {
	changed := slices.Clone(lines)

	for i, line := range changed {
		if j := strings.IndexFunc(line, unicode.IsDigit); j >= 0 {
			changed[i] = line[:j] + otherDigit(line[j]) + line[j+1:]

			return changed
		}
	}

	return append(changed, "drift")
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
	if !parsesAsStatements(b.statements) {
		return b.checkGoMod()
	}

	pinned := b.pinnedBy(examples)
	if len(pinned) == 0 {
		return b.unmatched(examples)
	}

	for _, found := range pinned {
		if b.printsOutput(&examples[found]) {
			return ""
		}
	}

	return b.outputDiffers(&examples[pinned[0]])
}

// checkGoMod checks the block that holds no Go statement, which is read as a
// go.mod snippet: it must show the module path the README promises and mention
// this module.
func (b *readmeBlock) checkGoMod() string {
	if slices.Contains(b.code, userModule) && mentions(b.code, goRatingModule) {
		return ""
	}

	return fmt.Sprintf("the block holds no Go statement, so it is read as a go.mod snippet: "+
		"it must have the line `%s` and mention `%s`, but its lines are %q. %s",
		userModule, goRatingModule, b.code, readmeRule)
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

// printsOutput reports whether the example prints every output the block shows:
// its // Output: comment and the text block that follows it.
func (b *readmeBlock) printsOutput(found *example) bool {
	return (b.output == nil || slices.Equal(found.output, b.output)) &&
		(b.text == nil || slices.Equal(found.output, b.text))
}

// unmatched explains that no example contains the lines of the block.
func (b *readmeBlock) unmatched(examples []example) string {
	first := firstUnmatched(examples, b.statements)

	return fmt.Sprintf("no example contains its lines in this order: the first line without a match "+
		"is README.md:%d, %s. %s", b.lineOf(first), describe(b.statements[first]), readmeRule)
}

// lineOf returns the README line of the i-th statement of the block.
func (b *readmeBlock) lineOf(i int) int {
	next := 0

	for _, statement := range b.statements[:i+1] {
		for next < len(b.code) && b.code[next] != statement {
			next++
		}

		next++
	}

	return b.line + next
}

// describe names a line of the README the way a reader finds it.
func describe(line string) string {
	if line == "" {
		return "the blank line"
	}

	return strconv.Quote(line)
}

// outputDiffers explains why the example, which has the lines of the block,
// does not print the output the block shows: its // Output: comment, or else
// the text block that follows it.
func (b *readmeBlock) outputDiffers(found *example) string {
	shown := b.output
	if shown == nil {
		shown = b.text
	}

	return fmt.Sprintf("its lines are those of %s, but the output it shows is not the // Output: "+
		"comment of that example: %s. %s", found.where, firstDifference(shown, found.output), readmeRule)
}

// firstDifference describes the first line at which the output the README shows
// differs from what the example prints; a missing line reads as nothing.
func firstDifference(shown, printed []string) string {
	for i := range max(len(shown), len(printed)) {
		if i >= len(shown) || i >= len(printed) || shown[i] != printed[i] {
			return fmt.Sprintf("its line %d shows %s where the example prints %s", i+1, at(shown, i), at(printed, i))
		}
	}

	return ""
}

// at returns the i-th line between backticks, or nothing when there is none.
func at(lines []string, i int) string {
	if i >= len(lines) {
		return "nothing"
	}

	return "`" + lines[i] + "`"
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
func containsRun(have, want []string) bool {
	for start := range max(len(have)-len(want)+1, 0) {
		if slices.Equal(have[start:start+len(want)], want) {
			return true
		}
	}

	return len(want) == 0
}

// firstUnmatched returns the index of the first line of want that ends the
// longest prefix of want that no example contains as a contiguous run.
func firstUnmatched(examples []example, want []string) int {
	for i := range want {
		prefix := want[:i+1]

		if !slices.ContainsFunc(examples, func(found example) bool { return containsRun(found.body, prefix) }) {
			return i
		}
	}

	return max(len(want)-1, 0)
}
