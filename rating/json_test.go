package rating_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

// TestRecordsJSON checks that the record types marshal with lower-case json
// field names like every other exported result type of the library.
func TestRecordsJSON(t *testing.T) {
	t.Parallel()

	standing, err := json.Marshal(rating.Standing[string, elo.Skill]{Key: "a", Skill: elo.Skill{Rating: 1500}})
	if err != nil {
		t.Fatalf("marshal Standing returned error: %v", err)
	}

	if want := `{"key":"a","skill":{"rating":1500}}`; string(standing) != want {
		t.Fatalf("Standing marshals to %s, want %s", string(standing), want)
	}

	recorded, err := json.Marshal(rating.Recorded[string, elo.Skill]{
		Key:   "a",
		Skill: elo.Skill{Rating: 1500},
		Known: true,
	})
	if err != nil {
		t.Fatalf("marshal Recorded returned error: %v", err)
	}

	if want := `{"key":"a","skill":{"rating":1500},"known":true}`; string(recorded) != want {
		t.Fatalf("Recorded marshals to %s, want %s", string(recorded), want)
	}
}
