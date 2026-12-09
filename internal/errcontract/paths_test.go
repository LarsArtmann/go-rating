package errcontract

import (
	"errors"
	"slices"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
)

// TestPathViolations proves that every rule of a path fails a path that breaks
// it and passes one that keeps it.
func TestPathViolations(t *testing.T) {
	t.Parallel()

	kept := errorfamily.NewRejection("sample.kept", "a kept sample")
	other := errorfamily.NewRejection("sample.other", "another sample")
	stray := errorfamily.NewRejection("sample.stray", "a sample no path reaches")

	tests := []struct {
		name      string
		want      []Sentinel
		paths     []Path
		brokenIn  string
		violation string
	}{
		{
			name: "a path that keeps the contract",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "kept",
				Trigger:  func() error { return errorcontext.Of(kept, "the sample is %d", 1) },
				Sentinel: kept,
				Message:  "the sample is 1",
			}},
		},
		{
			name:      "a path without a trigger",
			want:      []Sentinel{Rejection("sample.kept", kept)},
			paths:     []Path{{Name: "no trigger", Sentinel: kept, Message: "the sample is 1"}},
			brokenIn:  "no trigger",
			violation: `path "no trigger": it has no trigger`,
		},
		{
			name: "a call that returns no error",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "no error",
				Trigger:  func() error { return nil },
				Sentinel: kept,
				Message:  "the sample is 1",
			}},
			brokenIn:  "no error",
			violation: `path "no error": the call returned no error`,
		},
		{
			name: "an error of another sentinel",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "other sentinel",
				Trigger:  func() error { return errorcontext.Of(other, "the sample is %d", 1) },
				Sentinel: kept,
				Message:  "the sample is 1",
			}},
			brokenIn:  "other sentinel",
			violation: `path "other sentinel": the error does not match its sentinel: "[rejection:sample.other] the sample is 1"`,
		},
		{
			name: "an error of another kind",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "plain error",
				Trigger:  func() error { return errors.New("a plain error") },
				Sentinel: kept,
				Message:  "a plain error",
			}},
			brokenIn:  "plain error",
			violation: `path "plain error": message "a plain error" does not start with "[rejection:sample.kept] "`,
		},
		{
			name: "another message",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "other message",
				Trigger:  func() error { return errorcontext.Of(kept, "the sample is %d", 2) },
				Sentinel: kept,
				Message:  "the sample is 1",
			}},
			brokenIn:  "other message",
			violation: `path "other message": message is "[rejection:sample.kept] the sample is 2", want "[rejection:sample.kept] the sample is 1"`,
		},
		{
			name: "a message that repeats its code",
			want: []Sentinel{Rejection("sample.kept", kept)},
			paths: []Path{{
				Name:     "repeated code",
				Trigger:  func() error { return errorcontext.Of(kept, "%s is what is wrong", "sample.kept") },
				Sentinel: kept,
				Message:  "sample.kept is what is wrong",
			}},
			brokenIn:  "repeated code",
			violation: `path "repeated code": message "[rejection:sample.kept] sample.kept is what is wrong" repeats its code "sample.kept"`,
		},
		{
			name: "a sentinel that no path reaches",
			want: []Sentinel{Rejection("sample.kept", kept), Rejection("sample.stray", stray)},
			paths: []Path{{
				Name:     "kept",
				Trigger:  func() error { return errorcontext.Of(kept, "the sample is %d", 1) },
				Sentinel: kept,
				Message:  "the sample is 1",
			}},
			brokenIn:  "sample.stray",
			violation: `sentinel "sample.stray": no path reaches it`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := PathViolations(tt.want, tt.paths...)
			if tt.brokenIn == "" {
				if len(found) != 0 {
					t.Fatalf("PathViolations() = %q, want none", found)
				}

				return
			}

			if !slices.Contains(found, tt.violation) {
				t.Errorf("PathViolations() = %q, want it to contain %q", found, tt.violation)
			}
		})
	}
}
