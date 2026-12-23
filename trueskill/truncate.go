package trueskill

import (
	"math"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// ErrFloatingPoint reports that the truncated Gaussian update underflowed the
// standard normal distribution or left its valid range, so no reliable
// variance update exists. Every check accepts these inputs, and the Python
// reference rejects them the same way:
//   - a decided match of two sides far apart: with newcomers' deviations from
//     about 500 points, for example 575, a standardized difference of 43.6,
//     where the distribution function underflows to 0;
//   - a tie of two sides far apart: with newcomers' deviations from about 510
//     points, for example 520, where the interval of the draw underflows to a
//     denominator of 0;
//   - a sigma of about 1.3e154 or more, whose square overflows the precision
//     of the match and leaves it without one;
//   - both weights 0 in a decided match of single competitors, where the draw
//     margin grows to 562 standardized;
//   - every tie under New(DrawProbability(0)), whose draw margin is 0, so the
//     interval of the draw is empty.
var ErrFloatingPoint error = errorfamily.NewRejection(
	"trueskill.floating_point",
	"floating point underflow in the truncated Gaussian update",
)

// vWin is V for a decided match: the standardized mean shift of a performance
// difference with standardized mean diff and draw margin margin. When the
// distribution function underflows to zero the limit -x is returned.
func vWin(diff, margin float64) float64 {
	x := diff - margin
	if cdf := mathx.NormalCDF(x); cdf != 0 {
		return mathx.NormalPDF(x) / cdf
	}

	return -x
}

// wWin is W for a decided match: the fraction of variance the match removes.
// It reports an error wrapping ErrFloatingPoint when that fraction is not
// strictly between zero and one.
func wWin(diff, margin float64) (float64, error) {
	const (
		// noRemoval is the exclusive lower bound of a valid fraction.
		noRemoval = 0.0
		// allRemoval is the exclusive upper bound of a valid fraction.
		allRemoval = 1.0
	)

	x := diff - margin
	v := vWin(diff, margin)

	w := v * (v + x)
	if !(noRemoval < w && w < allRemoval) {
		return 0, errorcontext.Of(ErrFloatingPoint,
			"the match removes a variance fraction of %g, but a fraction must be between 0 and 1 "+
				"(standardized difference %.3g, standardized draw margin %.3g)",
			w, diff, margin)
	}

	return w, nil
}

// vDraw is V for a tie: the standardized mean shift of a performance
// difference with standardized mean diff and draw margin margin, mirrored to
// the loss side when diff is negative. Its denominator is never 0 in a result:
// wDraw, which runs on the same interval, reports an error first then.
func vDraw(diff, margin float64) float64 {
	const (
		// negativeSign mirrors the shift for a difference below zero.
		negativeSign = -1.0
		// positiveSign keeps the shift for a difference at or above zero.
		positiveSign = 1.0
	)

	abs := math.Abs(diff)
	a := margin - abs
	b := -margin - abs
	denom := mathx.NormalCDF(a) - mathx.NormalCDF(b)
	shift := (mathx.NormalPDF(b) - mathx.NormalPDF(a)) / denom

	sign := positiveSign
	if diff < 0 {
		sign = negativeSign
	}

	return sign * shift
}

// wDraw is W for a tie: the fraction of variance the drawn match removes. It
// reports an error wrapping ErrFloatingPoint when the distribution interval
// underflows to a zero denominator.
func wDraw(diff, margin float64) (float64, error) {
	abs := math.Abs(diff)
	a := margin - abs
	b := -margin - abs

	denom := mathx.NormalCDF(a) - mathx.NormalCDF(b)
	if denom == 0 {
		return 0, errorcontext.Of(ErrFloatingPoint,
			"the draw interval has denominator 0 for standardized difference %.3g and standardized draw margin %.3g, "+
				"but a denominator must not be 0",
			diff, margin)
	}

	v := vDraw(abs, margin)

	return v*v + (a*mathx.NormalPDF(a)-b*mathx.NormalPDF(b))/denom, nil
}
