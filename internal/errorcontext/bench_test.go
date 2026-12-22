package errorcontext

import (
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// BenchmarkOf measures Of on a bare sentinel of the library, the shape of
// every call site that states what is wrong in place of the generic message.
func BenchmarkOf(b *testing.B) {
	b.ReportAllocs()

	cause := errorfamily.NewRejection("benchmark.cause", "a cause")

	for b.Loop() {
		_ = Of(cause, "side %d has rating %v", 0, "NaN")
	}
}

// BenchmarkIn measures In on a bare sentinel and, in the Wrapped case, on the
// statement that Of built from that sentinel, the shape of every call site
// that names the place where an error arose.
func BenchmarkIn(b *testing.B) {
	b.ReportAllocs()

	cause := errorfamily.NewRejection("benchmark.cause", "a cause")

	stated := Of(cause, "side %d has rating %v", 0, "NaN")

	b.Run("Sentinel", func(b *testing.B) {
		for b.Loop() {
			_ = In(cause, "the duel between sides %d and %d", 0, 1)
		}
	})

	b.Run("Wrapped", func(b *testing.B) {
		for b.Loop() {
			_ = In(stated, "the duel between sides %d and %d", 0, 1)
		}
	})
}
