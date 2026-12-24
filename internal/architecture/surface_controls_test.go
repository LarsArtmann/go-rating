package architecture

import (
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

// plantedSource declares exported and private names side by side, with a
// generic type and a method on it, a generic alias, a generic function, methods
// on a pointer receiver, a tag, embedded types and an alias.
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
	base
	Duel(a, b S, outcome Outcome) (S, S, error)
	private()
}

func New(options ...Option) (*Skill, error) { return nil, nil }

func Erase[S Skill](system z.System[S]) Any { return nil }

func (s Skill) Score() float64 { return s.Rating }

func (s *Skill) Rate(keys []int, m Match) (Snapshot, error) { return nil, nil }

func (s *Skill) hidden() {}

type Pair[A comparable, B any] struct {
	First  A
	second B
}

func (p *Pair[A, B]) Second() B { var zero B; return zero }

func hiddenFunc() {}
`

// plantedSurface is what the extractor must list for plantedSource: the
// private names and the private embedded types stay out.
var plantedSurface = []string{
	"struct Skill",
	"field Skill.Rating float64 `json:\"rating\"`",
	"alias Any = z.System[Skill]",
	"type Option func(*Skill) error",
	"const Loss Outcome",
	"const Draw",
	"var ErrBroken",
	"interface Duel[S Skill]",
	"embed Duel.z.Base[S]",
	"imethod Duel.Duel func(a, b S, outcome Outcome) (S, S, error)",
	"func New(options ...Option) (*Skill, error)",
	"func Erase[S Skill](system z.System[S]) Any",
	"method Skill.Score func() float64",
	"method Skill.Rate func(keys []int, m Match) (Snapshot, error)",
	"struct Pair[A comparable, B any]",
	"field Pair.First A",
	"method Pair.Second func() B",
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

// plantedDifferences feeds known lists to the comparator: count is how many
// differences it must report, and first a part of the first one.
var plantedDifferences = []struct {
	name  string
	got   []string
	want  []string
	count int
	first string
}{
	{name: "the same lines", got: []string{"a", "b"}, want: []string{"a", "b"}},
	{
		name:  "a line added",
		got:   []string{"a", "b", "c"},
		want:  []string{"a", "b"},
		count: 1,
		first: "exports a line the oracle lacks: \"c\",",
	},
	{
		name:  "a line removed",
		got:   []string{"a"},
		want:  []string{"a", "b"},
		count: 1,
		first: "names a line the package lacks: \"b\"",
	},
	{
		name:  "a signature changed",
		got:   []string{"a x"},
		want:  []string{"a y"},
		count: 2,
		first: "lacks: \"a x\",",
	},
	{
		name:  "the order changed",
		got:   []string{"b", "a"},
		want:  []string{"a", "b"},
		count: 1,
		first: "the order changed at line 1",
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
			case len(got) != tt.count:
				t.Errorf("surfaceDiff(%q, %q) = %q, want %d difference(s)", tt.got, tt.want, got, tt.count)
			case tt.first != "" && !strings.Contains(got[0], tt.first):
				t.Errorf(
					"surfaceDiff(%q, %q) = %q, want the first difference to contain %q",
					tt.got, tt.want, got, tt.first)
			}
		})
	}
}
