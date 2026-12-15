// This file pins the JSON of a fit result: the keys are the lower-case names every result type of the library uses.

package davidson_test

import (
	"encoding/json"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
)

// TestResultJSON checks that a fit result marshals under lower-case keys.
func TestResultJSON(t *testing.T) {
	t.Parallel()

	result := davidson.Result[string]{
		Skills: map[string]davidson.Skill{"a": {Ability: 0.5}},
		Tie:    1,
	}

	got, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	if want := `{"skills":{"a":{"ability":0.5}},"tie":1}`; string(got) != want {
		t.Fatalf("json.Marshal gave %s, want %s", got, want)
	}
}
