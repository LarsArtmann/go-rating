// This file pins the JSON of a skill: the keys are the lower-case names every result type of the library uses.

package whr_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/larsartmann/go-rating/whr"
)

// TestSkillJSON checks that a skill marshals under lower-case keys.
func TestSkillJSON(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(whr.Skill{Rating: 1500, Deviation: 100})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	if want := `{"rating":1500,"deviation":100}`; string(got) != want {
		t.Fatalf("json.Marshal gave %s, want %s", got, want)
	}
}
