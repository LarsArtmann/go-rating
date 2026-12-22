// This file holds the dense-matrix algebra behind the match quality: the matrix of a quadratic form, its determinants and its Gaussian elimination with partial pivoting.

package trueskill

import (
	"math"

	"github.com/larsartmann/go-rating/internal/mathx"
)

// noMatrixEntry is the value of a cell that stays empty.
const noMatrixEntry = 0.0

// crossProduct returns factor times aᵀ d a, the symmetric matrix of the
// products of the rows of the comparison matrix a with cols columns, each
// member contributing its entry of weights, or full participation when
// weights is nil. cols is the number of members of the match and never
// zero, because comparisonMatrix rejects a match without members.
func crossProduct(a []float64, cols int, weights []float64, factor float64) []float64 {
	pairs := len(a) / cols

	out := make([]float64, pairs*pairs)
	for i := range pairs {
		for other := i; other < pairs; other++ {
			sum := noMatrixEntry

			for member := range cols {
				weight := fullParticipation
				if weights != nil {
					weight = weights[member]
				}

				sum += a[i*cols+member] * weight * a[other*cols+member]
			}

			out[i*pairs+other], out[other*pairs+i] = factor*sum, factor*sum
		}
	}

	return out
}

// addTo adds the matrix from to the matrix to, entry by entry.
func addTo(to, from []float64) {
	for i := range from {
		to[i] += from[i]
	}
}

// rowSums returns the rectangular matrix a of rows by cols times the vector
// v of length cols. cols is the number of members of the match and never
// zero, because comparisonMatrix rejects a match without members.
func rowSums(a []float64, cols int, v []float64) []float64 {
	out := make([]float64, len(a)/cols)
	for i := range out {
		for k := range v {
			out[i] += a[i*cols+k] * v[k]
		}
	}

	return out
}

// qualityParts returns the quadratic form startᵀ middle⁻¹ start and the
// determinants of scaled and middle, square matrices of the order of start,
// or false when one is singular or the elimination is not finite.
func qualityParts(scaled, middle, start []float64) (float64, float64, float64, bool) {
	// Elimination overwrites its right-hand side with the solution.
	rhs := append([]float64(nil), start...)
	order := len(start)

	detScaled, ok := eliminate(scaled, order, nil)
	if !ok {
		return noQuality, noQuality, noQuality, false
	}

	detMiddle, ok := eliminate(middle, order, rhs)
	if !ok {
		return noQuality, noQuality, noQuality, false
	}

	solveUpper(middle, order, rhs)

	var form float64
	for i := range start {
		form += start[i] * rhs[i]
	}

	return form, detScaled, detMiddle, mathx.Finite(form)
}

// eliminate reduces the square matrix a of order n to upper triangular form
// in place by Gaussian elimination with partial pivoting, doing the same to
// the right-hand side b unless it is nil. It returns the determinant, and
// false when a pivot is not positive, which for these positive definite
// matrices means singular.
func eliminate(a []float64, n int, b []float64) (float64, bool) {
	det := fullParticipation

	for col := range n {
		pivot := largestPivot(a, n, col)
		if !(a[pivot*n+col] > noQuality) || !mathx.Finite(a[pivot*n+col]) {
			return noQuality, false
		}

		if pivot != col {
			swapRows(a, n, b, pivot, col)

			det = -det
		}

		det *= a[col*n+col]
		removeBelow(a, n, b, col)
	}

	return det, true
}

// largestPivot returns the row at or below col whose entry in col is largest.
func largestPivot(a []float64, n, col int) int {
	best := col
	for row := col + 1; row < n; row++ {
		if math.Abs(a[row*n+col]) > math.Abs(a[best*n+col]) {
			best = row
		}
	}

	return best
}

// swapRows exchanges the rows pivotRow and targetRow of a, and of b when it is not nil.
func swapRows(a []float64, n int, b []float64, pivotRow, targetRow int) {
	for k := range n {
		a[pivotRow*n+k], a[targetRow*n+k] = a[targetRow*n+k], a[pivotRow*n+k]
	}

	if b != nil {
		b[pivotRow], b[targetRow] = b[targetRow], b[pivotRow]
	}
}

// removeBelow subtracts from every row below col a multiple of row col that
// clears its entry in col, in a and likewise in b.
func removeBelow(a []float64, n int, b []float64, col int) {
	for row := col + 1; row < n; row++ {
		factor := a[row*n+col] / a[col*n+col]
		for k := col; k < n; k++ {
			a[row*n+k] -= factor * a[col*n+k]
		}

		if b != nil {
			b[row] -= factor * b[col]
		}
	}
}

// solveUpper solves a x = b by back substitution over the upper triangular a
// of order n, storing x in b.
func solveUpper(a []float64, n int, b []float64) {
	for row := n - 1; row >= 0; row-- {
		for k := row + 1; k < n; k++ {
			b[row] -= a[row*n+k] * b[k]
		}

		b[row] /= a[row*n+row]
	}
}
