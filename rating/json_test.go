package rating_test

import (
	jsonv1 "encoding/json"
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

// TestMatchJSON checks that Match marshals under its lower-case json tags,
// ranks and weights, as the fifth decision record pins them. No tag omits an
// empty value: encoding/json/v2, the encoder of this file, writes a nil Ranks
// or Weights as an empty array, and encoding/json writes it as null, so the
// test pins both outputs.
func TestMatchJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		m    rating.Match
		want string // what encoding/json/v2 writes
		v1   string // what encoding/json writes for the same value
	}{
		{"zero match", rating.Match{}, `{"ranks":[],"weights":[]}`, `{"ranks":null,"weights":null}`},
		{
			"ranks only",
			rating.Match{Ranks: []int{0, 1}},
			`{"ranks":[0,1],"weights":[]}`,
			`{"ranks":[0,1],"weights":null}`,
		},
		{
			"ranks and weights",
			rating.Match{Ranks: []int{0, 1}, Weights: [][]float64{{1}, {0.5}}},
			`{"ranks":[0,1],"weights":[[1],[0.5]]}`,
			`{"ranks":[0,1],"weights":[[1],[0.5]]}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tc.m)
			if err != nil {
				t.Fatalf("marshal Match returned error: %v", err)
			}

			if string(got) != tc.want {
				t.Errorf("Match marshals to %s, want %s", got, tc.want)
			}

			checkMatchV1(t, tc.m, tc.v1)
		})
	}
}

// checkMatchV1 fails t unless encoding/json marshals m to want.
func checkMatchV1(t *testing.T, m rating.Match, want string) {
	t.Helper()

	got, err := jsonv1.Marshal(m)
	if err != nil {
		t.Fatalf("marshal Match with encoding/json returned error: %v", err)
	}

	if string(got) != want {
		t.Errorf("Match marshals with encoding/json to %s, want %s", got, want)
	}
}
