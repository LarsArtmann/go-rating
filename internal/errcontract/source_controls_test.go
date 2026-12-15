package errcontract

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSource is one rule of the call scan, its fake production file and the
// violations the scan must report for the file.
type fakeSource struct {
	name string
	body string
	want []string
}

// ofErr is a file whose Of call takes err, the error of a call: the statement
// of the sentinel would be replaced.
const ofErr = `package fake

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

var ErrFake error = errorfamily.NewRejection("fake.condition", "a fake sentinel")

func broken() error {
	err := errOfCall()

	return errorcontext.Of(err, "a place")
}

func errOfCall() error {
	return ErrFake
}
`

// ofNil is a file whose Of call takes nil.
const ofNil = `package fake

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

var ErrFake error = errorfamily.NewRejection("fake.condition", "a fake sentinel")

func broken() error {
	return errorcontext.Of(nil, "a place")
}
`

// ofCall is a file whose Of call builds the sentinel it names.
const ofCall = `package fake

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

func broken() error {
	return errorcontext.Of(errorfamily.NewRejection("fake.condition", "a fake sentinel"), "a place")
}
`

// inSentinel is a file whose In call takes a sentinel instead of the error of
// a call.
const inSentinel = `package fake

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

var ErrFake error = errorfamily.NewRejection("fake.condition", "a fake sentinel")

func broken() error {
	return errorcontext.In(ErrFake, "a place")
}
`

// familyBuilt is a file that builds an Error of go-error-family outside a
// var declaration.
const familyBuilt = `package fake

import errorfamily "github.com/larsartmann/go-error-family"

func built() error {
	return errorfamily.NewRejection("fake.condition", "a fake sentinel")
}
`

// clean is a file that keeps the shape of an error: the sentinel is declared,
// Of names it, In takes the error of a call, and NilOption names it.
const clean = `package fake

import (
	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

var ErrFake error = errorfamily.NewRejection("fake.condition", "a fake sentinel")

func placed() error {
	return errorcontext.Of(ErrFake, "the fit of a dataset")
}

func option(position int) error {
	return errorcontext.NilOption(ErrFake, position)
}

func wrapped(reason error) error {
	return errorcontext.In(reason, "a place")
}
`

// TestSourceScanControls proves the call scan reports every shape it exists
// for and passes a file that keeps the shape: one fake production file per
// rule, written to a fresh directory and scanned like the module.
func TestSourceScanControls(t *testing.T) {
	t.Parallel()

	for _, fake := range sourceControls() {
		t.Run(fake.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			dir := filepath.Join(root, "fake")

			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatalf("making %s: %v", dir, err)
			}

			path := filepath.Join(dir, "fake.go")
			if err := os.WriteFile(path, []byte(fake.body), 0o600); err != nil {
				t.Fatalf("writing %s: %v", path, err)
			}

			var got []string

			err := walkProductionFiles(root, func(walked string, file *ast.File, fset *token.FileSet) error {
				got = append(got, newSource(walked, file, fset).callViolations()...)

				return nil
			})
			if err != nil {
				t.Fatalf("scanning %s: %v", root, err)
			}

			if strings.Join(bareViolations(got), "\n") != strings.Join(fake.want, "\n") {
				t.Errorf("the scan reported %q, want %q", got, fake.want)
			}
		})
	}
}

// bareViolations strips the file and the line every violation is reported
// with, because the fake file lives at a path the test cannot know before it
// writes it.
func bareViolations(reported []string) []string {
	bare := make([]string, 0, len(reported))

	for _, violation := range reported {
		if _, text, found := strings.Cut(violation, ": "); found {
			violation = text
		}

		bare = append(bare, violation)
	}

	return bare
}

// sourceControls lists one fake production file per rule of the call scan,
// with the violations the scan must report, the clean file last.
func sourceControls() []fakeSource {
	return []fakeSource{
		{
			name: "of takes the error of a call",
			body: ofErr,
			want: []string{"Of must name a sentinel, not err, the error of a call: In places that error"},
		},
		{
			name: "of takes nil",
			body: ofNil,
			want: []string{"Of must name a sentinel, not nil"},
		},
		{
			name: "of builds a sentinel",
			body: ofCall,
			want: []string{
				"Of must name a sentinel, not build one with a call",
				"an Error of go-error-family is built outside a sentinel declaration: " +
					"declare a sentinel, or use the error context",
			},
		},
		{
			name: "in takes a sentinel",
			body: inSentinel,
			want: []string{"In must take the error of a call, not a sentinel: Of states what is wrong for a sentinel"},
		},
		{
			name: "family built outside a declaration",
			body: familyBuilt,
			want: []string{
				"an Error of go-error-family is built outside a sentinel declaration: " +
					"declare a sentinel, or use the error context",
			},
		},
		{
			name: "clean file",
			body: clean,
			want: nil,
		},
	}
}
