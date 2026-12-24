package architecture

import (
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

// plantedSource declares exported and private names side by side, with a
// generic function, methods on a pointer receiver, a tag, an embedded type and
// an alias.
const plantedSource = `package p

type hidden struct{ Field int }

type Skill struct {
	Rating  float64 ` + "`json:\"rating\"`" + `
	private []int
	embedded
}

type Any = z.System[Skill]

type Option func(*Skill) error

const (
	Loss Outcome = iota
	Draw
	loss
)

var (
	ErrBroken = z.ErrNil
	hidden    int
)

type Duel[S Skill] interface {
	z.Base[S]
	Duel(a, b S, outcome Outcome) (S, S, error)
	private()
}

func New(options ...Option) (*Skill, error) { return nil, nil }

func Erase[S Skill](system z.System[S]) Any { return nil }

func (s Skill) Score() float64 { return s.Rating }

func (s *Skill) Rate(keys []int, m Match) (Snapshot, error) { return nil, nil }

func (s *Skill) hidden() {}

func hiddenFunc() {}
`

// plantedSurface is what the extractor must list for plantedSource.
var plantedSurface = []string{
	"struct Skill",
	"field Skill.Rating float64 `json:\"rating\"`",
	"embed Skill.embedded",
	"alias Any = z.System[Skill]",
	"type Option func(*Skill) error",
	"const Loss Outcome",
	"const Draw Outcome",
	"var ErrBroken",
	"interface Duel[S Skill]",
	"embed Duel.z.Base[S]",
	"imethod Duel.Duel func(a, b S, outcome Outcome) (S, S, error)",
	"func New(options ...Option) (*Skill, error)",
	"func Erase[S Skill](system z.System[S]) Any",
	"method Skill.Score func() float64",
	"method Skill.Rate func(keys []int, m Match) (Snapshot, error)",
}

// TestSurfaceListsOnlyExportedDeclarations parses the planted source and
// requires its exported declarations, and nothing private, as lines.
func TestSurfaceListsOnlyExportedDeclarations(t *testing.T) {
	t.Parallel()

	file, err := parser.ParseFile(token.NewFileSet(), "planted.go", plantedSource, 0)
	if err != nil {
		t.Fatalf("parsing the planted source: %v", err)
	}

	if got := declarationLines(file); !slices.Equal(got, plantedSurface) {
		t.Errorf("declarationLines = %q, want %q", got, plantedSurface)
	}
}

// plantedDifferences feeds known lists to the comparator.
var plantedDifferences = []struct {
	name    string
	got     []string
	want    []string
	message string
}{
	{name: "the same lines", got: []string{"a", "b"}, want: []string{"a", "b"}},
	{
		name:    "a line added",
		got:     []string{"a", "b", "c"},
		want:    []string{"a", "b"},
		message: "exports a line the oracle lacks: \"c\",",
	},
	{
		name:    "a line removed",
		got:     []string{"a"},
		want:    []string{"a", "b"},
		message: "names a line the package lacks: \"b\"",
	},
	{name: "a signature changed", got: []string{"a x"}, want: []string{"a y"}, message: "lacks: \"a x\","},
	{
		name:    "the order changed",
		got:     []string{"b", "a"},
		want:    []string{"a", "b"},
		message: "the order changed at line 1",
	},
}

// TestSurfaceDiffNamesTheChange requires the comparator to stay silent on
// equal lists and to name the added, the missing and the reordered line.
func TestSurfaceDiffNamesTheChange(t *testing.T) {
	t.Parallel()

	for _, tt := range plantedDifferences {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := surfaceDiff(tt.got, tt.want)

			switch {
			case tt.message == "" && len(got) != 0:
				t.Errorf("surfaceDiff(%q, %q) = %q, want no difference", tt.got, tt.want, got)
			case tt.message != "" && (len(got) != 1 || !strings.Contains(got[0], tt.message)):
				t.Errorf(
					"surfaceDiff(%q, %q) = %q, want one difference that contains %q",
					tt.got,
					tt.want,
					got,
					tt.message,
				)
			}
		})
	}
}
