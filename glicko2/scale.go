// This file holds the transformed scale of Glicko-2: the rating and the deviation divided by the scale factor, on which the update of a rating period runs.

package glicko2

import "math"

// scale is a skill on the Glicko-2 scale of the paper: mu and phi are the
// rating and the deviation divided by the scale factor, with the rating moved
// so that 1500 maps to zero. The update of a rating period runs on this scale.
type scale struct {
	mu, phi float64
}

// toScale converts a skill of the Glicko scale to the Glicko-2 scale, step 2
// of the paper; the volatility is the same on both scales.
func toScale(skill Skill) scale {
	return scale{
		mu:  (skill.Rating - scaleCenter) / scaleFactor,
		phi: skill.Deviation / scaleFactor,
	}
}

// toSkill converts back to the Glicko scale, step 8 of the paper, keeping the
// volatility sigma the period ended at.
func (s scale) toSkill(sigma float64) Skill {
	return Skill{
		Rating:     scaleFactor*s.mu + scaleCenter,
		Deviation:  scaleFactor * s.phi,
		Volatility: sigma,
	}
}

// updated returns the skill after the paper's steps 6 to 8 for a player whose
// period produced the estimated variance v, the improvement deltaSum and the
// new volatility sigma.
func (s scale) updated(sigma, v, deltaSum float64) Skill {
	phiStar := math.Sqrt(s.phi*s.phi + sigma*sigma) // step 6

	phiPrime := 1 / math.Sqrt(1/(phiStar*phiStar)+1/v)
	muPrime := s.mu + phiPrime*phiPrime*deltaSum // step 7

	return scale{mu: muPrime, phi: phiPrime}.toSkill(sigma) // step 8
}
