// This file pins the JSON of a Skill: the keys are the lower-case names every skill type of the library uses.

package davidson_test

import (
	"encoding/json"
	"testing"

	"github.com/larsartmann/go-rating/davidson"
)

// TestSkillJSON checks that a skill marshals under lower-case keys.
func TestSkillJSON(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(davidson.Skill{Ability: 0.5})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	if want := `{"ability":0.5}`; string(got) != want {
		t.Fatalf("json.Marshal gave %s, want %s", got, want)
	}
}
