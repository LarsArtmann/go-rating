package rating_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestZZDebug(t *testing.T) {
	t.Parallel()
	for _, block := range readmeBlocks(readmeDebug()) {
		lines := texts(block.statements)
		source := "package snippet\n\nfunc _() {\n" + strings.Join(lines, "\n") + "\n}\n"
		_, err := parser.ParseFile(token.NewFileSet(), "snippet.go", source, parser.SkipObjectResolution)
		t.Logf("block %d: statements=%d err=%v lines=%q", block.number, len(lines), err, lines)
	}
}
