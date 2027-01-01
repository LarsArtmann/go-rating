// This file pins the JSON of a PeriodGame: the keys are the lower-case names every exported skill, game and result type of the library uses.

package glicko2_test

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"testing"

	"github.com/larsartmann/go-rating/glicko2"
	"github.com/larsartmann/go-rating/rating"
)

// TestPeriodGameJSON checks that a keyed game marshals under its lower-case
// json tags, on both encoders the module tests, and reads back unchanged.
func TestPeriodGameJSON(t *testing.T) {
	t.Parallel()

	game := glicko2.PeriodGame[string]{Player: "anna", Opponent: "bela", Outcome: rating.Win}
	want := `{"player":"anna","opponent":"bela","outcome":2}`

	got, err := json.Marshal(game)
	if err != nil {
		t.Fatalf("marshal PeriodGame returned error: %v", err)
	}

	if string(got) != want {
		t.Fatalf("PeriodGame marshals to %s, want %s", got, want)
	}

	checkPeriodGameV1(t, game, want)

	var back glicko2.PeriodGame[string]
	if err := json.Unmarshal([]byte(want), &back); err != nil {
		t.Fatalf("unmarshal PeriodGame returned error: %v", err)
	}

	if back != game {
		t.Errorf("PeriodGame reads back as %v, want %v", back, game)
	}
}

// checkPeriodGameV1 fails t unless encoding/json marshals game to want.
func checkPeriodGameV1(t *testing.T, game glicko2.PeriodGame[string], want string) {
	t.Helper()

	got, err := jsonv1.Marshal(game)
	if err != nil {
		t.Fatalf("marshal PeriodGame with encoding/json returned error: %v", err)
	}

	if string(got) != want {
		t.Errorf("PeriodGame marshals with encoding/json to %s, want %s", got, want)
	}
}
