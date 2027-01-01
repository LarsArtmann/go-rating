// This file holds the rating rules of the classic system beyond the constant
// K factor: the bands of a rating-keyed K schedule with their Option, the
// rating floor with its Option, and the validation and application of both.

package elo

import (
	"github.com/larsartmann/go-rating/internal/errorcontext"
	"github.com/larsartmann/go-rating/internal/mathx"
)

// maxBands is the most bands a K schedule holds. The schedule is stored as a
// fixed-size array so Elo stays comparable, which duel.CheckSystem needs to
// reject the zero value of a system by comparing it whole.
const maxBands = 8

// Band is one band of a rating-keyed K schedule: a side whose prior rating is
// at least From moves by K.
type Band struct {
	// From is the lower rating bound of the band, inclusive.
	From float64 `json:"from"`
	// K is the K factor of every duel whose side is rated at least From.
	K float64 `json:"k"`
}

// Schedule returns an Option that sets the rating-keyed K schedule: in every
// duel each side moves by the K of the last band whose From does not exceed
// its prior rating, and by the plain K factor when no band does. New rejects
// a schedule that holds more bands than fit, whose bands are not ordered by
// From from the lowest upward, or whose band lower bounds and K factors Elo
// cannot use.
func Schedule(bands ...Band) Option {
	return func(system *Elo) error {
		if len(bands) > maxBands {
			return errorcontext.Of(
				ErrInvalidOption,
				"the schedule has %d bands, at most %d fit, so pass at most %d bands",
				len(bands), maxBands, maxBands,
			)
		}

		copy(system.bands[:], bands)
		system.bandCount = len(bands)

		return nil
	}
}

// Floor returns an Option that sets the rating floor: a posterior rating
// below the floor comes out of Duel and Rate at the floor, so a rating at the
// floor cannot fall further. New rejects a floor that is not finite or does
// not sit below the initial rating.
func Floor(rating float64) Option {
	return func(e *Elo) error {
		e.floor = rating
		e.hasFloor = true

		return nil
	}
}

// validate rejects a configuration Elo cannot rate with.
func (e *Elo) validate() error {
	if !mathx.Finite(e.k) || e.k <= 0 {
		return errorcontext.Of(ErrInvalidOption, "k is %v, it must be finite and positive", e.k)
	}

	if !mathx.Finite(e.initial) {
		return errorcontext.Of(ErrInvalidOption, "initial rating is %v, it must be finite", e.initial)
	}

	if !mathx.Finite(e.homeAdvantage) {
		return errorcontext.Of(ErrInvalidOption, "home advantage is %v, it must be finite", e.homeAdvantage)
	}

	if err := e.validateFloor(); err != nil {
		return err
	}

	return e.validateBands()
}

// validateFloor rejects a floor that is not finite, and a floor that does not
// sit below the initial rating, which would hold every newcomer at it.
func (e *Elo) validateFloor() error {
	if !e.hasFloor {
		return nil
	}

	if !mathx.Finite(e.floor) {
		return errorcontext.Of(
			ErrInvalidOption,
			"floor is %v, it must be finite, so give a finite floor below the initial rating %v",
			e.floor,
			e.initial,
		)
	}

	if e.floor >= e.initial {
		return errorcontext.Of(
			ErrInvalidOption,
			"floor is %v, it must be below the initial rating %v, so lower the floor or raise the initial rating",
			e.floor,
			e.initial,
		)
	}

	return nil
}

// validateBands rejects every band of the schedule that Elo cannot use.
func (e *Elo) validateBands() error {
	for i, band := range e.bands[:e.bandCount] {
		if err := e.validateBand(i, band); err != nil {
			return err
		}
	}

	return nil
}

// validateBand rejects a band whose lower bound or K factor Elo cannot use,
// and a band whose order would leave the band of a rating ambiguous.
func (e *Elo) validateBand(i int, band Band) error {
	if err := validateBandValues(i, band); err != nil {
		return err
	}

	return e.validateBandOrder(i, band)
}

// validateBandValues rejects a band whose lower bound or K factor Elo cannot
// use: both must be finite, and the K factor positive.
func validateBandValues(i int, band Band) error {
	if !mathx.Finite(band.From) {
		return errorcontext.Of(
			ErrInvalidOption,
			"band %d has From %v, it must be finite, so give every band a finite lower bound",
			i,
			band.From,
		)
	}

	if !mathx.Finite(band.K) || band.K <= 0 {
		return errorcontext.Of(
			ErrInvalidOption,
			"band %d has K %v, it must be finite and positive, so give every band a positive K factor",
			i,
			band.K,
		)
	}

	return nil
}

// validateBandOrder rejects a band whose From does not exceed the From of the
// band before it, an order that would leave the band of a rating ambiguous.
func (e *Elo) validateBandOrder(i int, band Band) error {
	if i > 0 && band.From <= e.bands[i-1].From {
		return errorcontext.Of(
			ErrInvalidOption,
			"band %d has From %v, it must be greater than band %d's From %v, so list the bands by From from the lowest upward",
			i,
			band.From,
			i-1,
			e.bands[i-1].From,
		)
	}

	return nil
}

// kOf returns the K factor of a side rated prior: the K of the last band
// whose From does not exceed prior, or the plain K factor when no band does.
func (e *Elo) kOf(prior float64) float64 {
	for i := e.bandCount - 1; i >= 0; i-- {
		if e.bands[i].From <= prior {
			return e.bands[i].K
		}
	}

	return e.k
}

// flooredOf raises both posterior skills to the floor when one is set: a
// rating below the floor comes back at the floor, and no floor leaves the
// skills as the update produced them.
func (e *Elo) flooredOf(a, b Skill) (Skill, Skill) {
	if !e.hasFloor {
		return a, b
	}

	if a.Rating < e.floor {
		a.Rating = e.floor
	}

	if b.Rating < e.floor {
		b.Rating = e.floor
	}

	return a, b
}
