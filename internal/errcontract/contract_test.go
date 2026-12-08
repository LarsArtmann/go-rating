package errcontract

import (
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// TestViolations proves that every rule of the contract fails a sentinel that
// breaks it and passes one that keeps it.
func TestViolations(t *testing.T) {
	t.Parallel()

	kept := errorfamily.NewRejection("sample.kept", "a kept sample")
	twin := errorfamily.NewRejection("sample.shared", "one of two")
	other := errorfamily.NewRejection("sample.shared", "the other of two")

	tests := []struct {
		name      string
		want      []Sentinel
		brokenIn  string
		violation string
	}{
		{
			name:     "a sentinel that keeps the contract",
			want:     []Sentinel{Rejection("sample.kept", kept)},
			brokenIn: "",
		},
		{
			name:      "a code the error does not carry",
			want:      []Sentinel{Rejection("sample.other", kept)},
			brokenIn:  "sample.other",
			violation: `sentinel "sample.other": code is "sample.kept", want "sample.other"`,
		},
		{
			name:      "a code without its package",
			want:      []Sentinel{Rejection("kept", kept)},
			brokenIn:  "kept",
			violation: `sentinel "kept": the code does not start with its package "sample"`,
		},
		{
			name:      "a family the error does not have",
			want:      []Sentinel{Orchestration("sample.kept", kept)},
			brokenIn:  "sample.kept",
			violation: `sentinel "sample.kept": family is rejection, want orchestration`,
		},
		{
			name:      "a retryable error",
			want:      []Sentinel{Rejection("sample.soon", soon())},
			brokenIn:  "sample.soon",
			violation: `sentinel "sample.soon": it is retryable, want one the caller must not retry`,
		},
		{
			name:      "a message that repeats the code",
			want:      []Sentinel{Rejection("sample.bare", bare())},
			brokenIn:  "sample.bare",
			violation: `sentinel "sample.bare": message "[rejection:sample.bare] sample.bare" does not say what is wrong in plain words`,
		},
		{
			name:      "two sentinels with one code",
			want:      []Sentinel{Rejection("sample.shared", twin), Rejection("sample.shared", other)},
			brokenIn:  "sample.shared",
			violation: `sentinel "sample.shared": two sentinels share this code`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := Violations("sample", tt.want...)
			if tt.brokenIn == "" {
				if len(found) != 0 {
					t.Fatalf("Violations() = %q, want none", found)
				}

				return
			}

			if !contains(found, tt.violation) {
				t.Errorf("Violations() = %q, want it to contain %q", found, tt.violation)
			}
		})
	}
}

// soon is a transient, so retryable, error.
func soon() error {
	return errorfamily.NewTransient("sample.soon", "try again later")
}

// bare is a coded error whose message repeats its code instead of saying what
// is wrong.
func bare() error {
	return errorfamily.NewRejection("sample.bare", "sample.bare")
}

func contains(found []string, violation string) bool {
	for _, candidate := range found {
		if candidate == violation {
			return true
		}
	}

	return false
}
