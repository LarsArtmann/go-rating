package errorcontext

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestOfStatesWhatIsWrongAndPrintsTheCodeOnce(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.NewRejection("sample.rejected", "a sample rejection")
	broken := errorfamily.NewOrchestration("sample.broken", "a sample bug")

	tests := []struct {
		name        string
		cause       error
		statement   string
		args        []any
		wantCode    string
		wantFamily  errorfamily.Family
		wantMessage string
	}{
		{
			name:        "rejection with a formatted statement",
			cause:       rejected,
			statement:   "k is %v, it must be finite and positive",
			args:        []any{-1},
			wantCode:    "sample.rejected",
			wantFamily:  errorfamily.Rejection,
			wantMessage: "[rejection:sample.rejected] k is -1, it must be finite and positive",
		},
		{
			name:        "orchestration",
			cause:       broken,
			statement:   "position %d holds %T",
			args:        []any{0, "a string"},
			wantCode:    "sample.broken",
			wantFamily:  errorfamily.Orchestration,
			wantMessage: "[orchestration:sample.broken] position 0 holds string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Of(tt.cause, tt.statement, tt.args...)

			if !errors.Is(got, tt.cause) {
				t.Errorf("Of() = %v, errors.Is does not find %v in it", got, tt.cause)
			}

			if code := errorfamily.Code(got); code != tt.wantCode {
				t.Errorf("errorfamily.Code() = %q, want %q", code, tt.wantCode)
			}

			if family := errorfamily.Classify(got); family != tt.wantFamily {
				t.Errorf("errorfamily.Classify() = %v, want %v", family, tt.wantFamily)
			}

			if message := got.Error(); message != tt.wantMessage {
				t.Errorf("Error() = %q, want %q", message, tt.wantMessage)
			}

			prefix := "[" + tt.wantFamily.String() + ":" + tt.wantCode + "]"
			if times := strings.Count(got.Error(), prefix); times != 1 {
				t.Errorf("Error() = %q prints its code %d times, want once", got.Error(), times)
			}

			if errorfamily.IsRetryable(got) {
				t.Errorf("errorfamily.IsRetryable() = true, want false")
			}

			named, ok := errors.AsType[*errorfamily.Error](got)
			if !ok || named.Message() != fmt.Sprintf(tt.statement, tt.args...) {
				t.Errorf("the Error of go-error-family carries %q, want the statement", got)
			}
		})
	}
}

func TestInPutsThePlaceInFrontOfTheMessage(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.NewRejection("sample.rejected", "a sample rejection")

	stated := Of(rejected, "side %d has rating %v", 0, "NaN")

	tests := []struct {
		name        string
		err         error
		place       string
		args        []any
		wantMessage string
	}{
		{
			name:        "in front of a statement",
			err:         stated,
			place:       "the duel between sides %d and %d",
			args:        []any{0, 1},
			wantMessage: "[rejection:sample.rejected] the duel between sides 0 and 1: side 0 has rating NaN",
		},
		{
			name:        "in front of a bare sentinel",
			err:         rejected,
			place:       "the player",
			wantMessage: "[rejection:sample.rejected] the player: a sample rejection",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := In(tt.err, tt.place, tt.args...)

			if !errors.Is(got, rejected) {
				t.Errorf("In() = %v, errors.Is does not find %v in it", got, rejected)
			}

			if code := errorfamily.Code(got); code != "sample.rejected" {
				t.Errorf("errorfamily.Code() = %q, want %q", code, "sample.rejected")
			}

			if message := got.Error(); message != tt.wantMessage {
				t.Errorf("Error() = %q, want %q", message, tt.wantMessage)
			}

			if times := strings.Count(got.Error(), "sample.rejected"); times != 1 {
				t.Errorf("Error() = %q prints its code %d times, want once", got.Error(), times)
			}
		})
	}
}

func TestOfDoesNotChangeItsCause(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.NewRejection("sample.rejected", "a sample rejection")

	_ = Of(rejected, "side %d", 2)
	_ = In(rejected, "the player")

	if message := rejected.Message(); message != "a sample rejection" {
		t.Errorf("the sentinel's message = %q, want it unchanged", message)
	}

	if rejected.Cause() != nil {
		t.Errorf("the sentinel gained a cause %v", rejected.Cause())
	}
}

func TestAKeptErrorKeepsWhatItCarries(t *testing.T) {
	t.Parallel()

	cause := errors.New("a deeper cause")
	kept := errorfamily.NewRejection("sample.foreign", "a foreign message").
		WithCause(cause).
		WithContext("key", "value").
		WithExitCode(3).
		WithHTTPStatus(404)

	got := In(kept, "the duel")

	if !errors.Is(got, cause) {
		t.Errorf("In() = %v, errors.Is does not find the cause %v in it", got, cause)
	}

	named, ok := errors.AsType[*errorfamily.Error](got)
	if !ok {
		t.Fatalf("In() = %T, want the Error of go-error-family", got)
	}

	if named.ErrorContext()["key"] != "value" || named.ExitCode() != 3 || named.HTTPStatus() != 404 {
		t.Errorf("In() dropped what its error carried: context %v, exit code %d, HTTP status %d",
			named.ErrorContext(), named.ExitCode(), named.HTTPStatus())
	}

	if message := got.Error(); message != "[rejection:sample.foreign] the duel: a foreign message: a deeper cause" {
		t.Errorf("Error() = %q", message)
	}
}

func TestAnErrorOfAnotherProgramIsReturnedUnchanged(t *testing.T) {
	t.Parallel()

	plain := errors.New("a plain error")
	around := fmt.Errorf("a foreign wrapper: %w", errorfamily.NewRejection("sample.inside", "inside"))

	tests := []struct {
		name string
		err  error
	}{
		{name: "uncoded", err: plain},
		{name: "wrapping a coded error", err: around},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			//nolint:errorlint // the test asserts that the very same value comes back, not an error that wraps it
			if got := Of(tt.err, "side %d", 2); got != tt.err {
				t.Errorf("Of() = %v, want the unchanged error %v", got, tt.err)
			}

			//nolint:errorlint // the test asserts that the very same value comes back, not an error that wraps it
			if got := In(tt.err, "the player"); got != tt.err {
				t.Errorf("In() = %v, want the unchanged error %v", got, tt.err)
			}
		})
	}
}

func TestANilErrorStaysNil(t *testing.T) {
	t.Parallel()

	if got := Of(nil, "side %d", 2); got != nil {
		t.Errorf("Of() = %v, want nil", got)
	}

	if got := In(nil, "the player"); got != nil {
		t.Errorf("In() = %v, want nil", got)
	}
}

func TestCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		want string
		n    int
		noun string
	}{
		{want: "0 sides", n: 0, noun: "side"},
		{want: "1 side", n: 1, noun: "side"},
		{want: "2 sides", n: 2, noun: "side"},
		{want: "1 rank", n: 1, noun: "rank"},
		{want: "3 ranks", n: 3, noun: "rank"},
		{want: "-1 updates", n: -1, noun: "update"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := Count(tt.n, tt.noun); got != tt.want {
				t.Errorf("Count(%d, %q) = %q, want %q", tt.n, tt.noun, got, tt.want)
			}
		})
	}
}

// TestNilOption checks the error for a nil option: it matches the sentinel of
// the package and names the position, counted from one, and the way out.
func TestNilOption(t *testing.T) {
	t.Parallel()

	invalid := errorfamily.NewRejection("sample.invalid", "invalid option")

	for _, tt := range []struct {
		position int
		want     string
	}{
		{position: 0, want: "option 1 is nil, it must be one of the option functions of the package"},
		{position: 2, want: "option 3 is nil, it must be one of the option functions of the package"},
	} {
		err := NilOption(invalid, tt.position)

		if !errors.Is(err, invalid) || errorfamily.Code(err) != "sample.invalid" {
			t.Errorf("NilOption(%d) = %v, want an error with the code of %v", tt.position, err, invalid)
		}

		if got, want := err.Error(), "[rejection:sample.invalid] "+tt.want; got != want {
			t.Errorf("NilOption(%d) = %q, want %q", tt.position, got, want)
		}
	}
}
