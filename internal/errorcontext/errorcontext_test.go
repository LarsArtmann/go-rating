package errorcontext

import (
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestOfKeepsTheCauseReachableAndItsIdentity(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.NewRejection("sample.rejected", "a sample rejection")
	broken := errorfamily.NewOrchestration("sample.broken", "a sample bug")

	tests := []struct {
		name        string
		cause       error
		detail      string
		args        []any
		wantCode    string
		wantFamily  errorfamily.Family
		wantMessage string
	}{
		{
			name:        "rejection with a formatted detail",
			cause:       rejected,
			detail:      "side %d",
			args:        []any{2},
			wantCode:    "sample.rejected",
			wantFamily:  errorfamily.Rejection,
			wantMessage: "[rejection:sample.rejected] side 2: [rejection:sample.rejected] a sample rejection",
		},
		{
			name:        "rejection with a plain detail",
			cause:       rejected,
			detail:      "the player",
			wantCode:    "sample.rejected",
			wantFamily:  errorfamily.Rejection,
			wantMessage: "[rejection:sample.rejected] the player: [rejection:sample.rejected] a sample rejection",
		},
		{
			name:        "orchestration",
			cause:       broken,
			detail:      "side %d",
			args:        []any{2},
			wantCode:    "sample.broken",
			wantFamily:  errorfamily.Orchestration,
			wantMessage: "[orchestration:sample.broken] side 2: [orchestration:sample.broken] a sample bug",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Of(tt.cause, tt.detail, tt.args...)

			if !errors.Is(got, tt.cause) {
				t.Errorf("Of() = %v, it does not wrap %v", got, tt.cause)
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

			if errorfamily.IsRetryable(got) {
				t.Errorf("errorfamily.IsRetryable() = true, want false")
			}
		})
	}
}

func TestOfNestsWithoutLosingTheCause(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.NewRejection("sample.rejected", "a sample rejection")

	got := Of(Of(rejected, "opponent %d", 3), "player")

	if !errors.Is(got, rejected) {
		t.Errorf("Of() = %v, it does not wrap %v", got, rejected)
	}

	if code := errorfamily.Code(got); code != "sample.rejected" {
		t.Errorf("errorfamily.Code() = %q, want %q", code, "sample.rejected")
	}
}

func TestOfReturnsAnUncodedCauseUnchanged(t *testing.T) {
	t.Parallel()

	plain := errors.New("a plain error")

	//nolint:errorlint // the test asserts that the very same value comes back, not an error that wraps it
	if got := Of(plain, "side %d", 2); got != plain {
		t.Errorf("Of() = %v, want the unchanged cause %v", got, plain)
	}
}

func TestOfReturnsNilForANilCause(t *testing.T) {
	t.Parallel()

	if got := Of(nil, "side %d", 2); got != nil {
		t.Errorf("Of() = %v, want nil", got)
	}
}
