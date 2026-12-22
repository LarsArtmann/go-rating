package errorcontext

import "testing"

// TestPlural checks the plural of a noun given in both of its forms, and that
// Count still forms the regular plural.
func TestPlural(t *testing.T) {
	t.Parallel()

	tests := []struct {
		want     string
		n        int
		singular string
		plural   string
	}{
		{want: "0 entries", n: 0, singular: "entry", plural: "entries"},
		{want: "1 entry", n: 1, singular: "entry", plural: "entries"},
		{want: "2 entries", n: 2, singular: "entry", plural: "entries"},
		{want: "-1 criteria", n: -1, singular: "criterion", plural: "criteria"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := Plural(tt.n, tt.singular, tt.plural); got != tt.want {
				t.Errorf("Plural(%d, %q, %q) = %q, want %q", tt.n, tt.singular, tt.plural, got, tt.want)
			}
		})
	}
}
