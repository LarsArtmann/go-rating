// This file tests isNil, the check that reads a nil pointer as the zero value.

package duel

import "testing"

// nilCase is one value TestIsNil asks isNil about, with the answer it owes.
type nilCase struct {
	name  string
	value any
	want  bool
}

// TestIsNil checks that isNil tells every nilable value that is nil from any
// value that holds something: a nil interface, pointer, map, slice, channel
// and function are nil, while their filled counterparts and a struct are not.
func TestIsNil(t *testing.T) {
	t.Parallel()

	for _, tc := range nilCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := isNil(tc.value); got != tc.want {
				t.Errorf("isNil of a %s = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

// nilCases lists every nilable kind when it is nil and when it holds
// something, the interface first, and a struct, which cannot be nil.
func nilCases() []nilCase {
	var (
		nilPointer  *skill
		nilMap      map[int]skill
		nilSlice    []skill
		nilChannel  chan skill
		nilFunction func()
	)

	return []nilCase{
		{"nil interface", nil, true},
		{"nil pointer", nilPointer, true},
		{"nil map", nilMap, true},
		{"nil slice", nilSlice, true},
		{"nil channel", nilChannel, true},
		{"nil function", nilFunction, true},
		{"pointer", new(skill), false},
		{"map", map[int]skill{}, false},
		{"slice", []skill{}, false},
		{"channel", make(chan skill), false},
		{"function", func() {}, false},
		{"struct", skill{}, false},
	}
}
