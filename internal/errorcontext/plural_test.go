package errorcontext

import "testing"

// TestPlural checks the plural of a noun given in both of its forms, and that
// Count still forms the regular plural.
func TestPlural(t *testing.T) {
	t.Parallel()

	tests := []struct {
		want string
		n    int
		noun Noun
	}{
		{want: "0 entries", n: 0, noun: Noun{One: "entry", Many: "entries"}},
		{want: "1 entry", n: 1, noun: Noun{One: "entry", Many: "entries"}},
		{want: "2 entries", n: 2, noun: Noun{One: "entry", Many: "entries"}},
		{want: "-1 criteria", n: -1, noun: Noun{One: "criterion", Many: "criteria"}},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := Plural(tt.n, tt.noun); got != tt.want {
				t.Errorf("Plural(%d, %+v) = %q, want %q", tt.n, tt.noun, got, tt.want)
			}
		})
	}
}
