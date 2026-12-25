// SPDX-License-Identifier: GPL-3.0-or-later
package astro

import (
	"fmt"
	"math"
	"time"
)

// Opposition is the next geometric equality of geocentric Mars longitude
// and anti-solar longitude. It is not necessarily the closest approach.
type Opposition struct {
	EpochUTC            time.Time `json:"observation_epoch_utc"`
	EstimatedUTC        time.Time `json:"estimated_opposition_utc"`
	EarthDaysUntil      float64   `json:"earth_days_until"`
	SolarElongation     float64   `json:"solar_elongation_deg"`
	DistanceAU          float64   `json:"distance_au"`
	DistanceKM          float64   `json:"distance_km"`
	IlluminationPercent float64   `json:"illumination_percent"`
}

// OppositionOffset returns a signed longitude difference for opposition.
func OppositionOffset(epoch time.Time) (float64, error) {
	earth, err := Position(Earth, epoch)
	if err != nil {
		return 0, err
	}
	mars, err := Position(Mars, epoch)
	if err != nil {
		return 0, err
	}
	geocentric := mars.Position.Subtract(earth.Position)
	marsLongitude := math.Atan2(geocentric.Y, geocentric.X)
	antiSolar := math.Atan2(earth.Position.Y, earth.Position.X)
	return signedDegrees(degrees(marsLongitude - antiSolar)), nil
}

// NextOpposition scans at one-day intervals, then bisects a valid zero
// crossing. Discontinuities near conjunction are deliberately rejected.
// Search resolution is numerical precision, not a claim of observational
// accuracy. It stops before the end of the declared orbital model window.
func NextOpposition(epoch time.Time) (Opposition, error) {
	before, err := OppositionOffset(epoch)
	if err != nil {
		return Opposition{}, err
	}
	if math.Abs(before) < 1e-10 {
		return oppositionAt(epoch, epoch)
	}

	left := epoch
	for day := 1; day <= 900; day++ {
		right := epoch.Add(time.Duration(day) * EarthDay)
		if !right.Before(modelEnd) {
			right = modelEnd.Add(-time.Second)
		}
		if !right.After(left) {
			break
		}
		after, err := OppositionOffset(right)
		if err != nil {
			return Opposition{}, err
		}
		if before*after <= 0 && math.Abs(before-after) < 180 {
			event, err := bisectOpposition(left, right, before)
			if err != nil {
				return Opposition{}, err
			}
			return oppositionAt(epoch, event)
		}
		left, before = right, after
	}
	return Opposition{}, fmt.Errorf("no opposition found in the remaining model window")
}

func bisectOpposition(left, right time.Time, before float64) (time.Time, error) {
	for right.Sub(left) > time.Second {
		mid := left.Add(right.Sub(left) / 2)
		offset, err := OppositionOffset(mid)
		if err != nil {
			return time.Time{}, err
		}
		if before*offset <= 0 {
			right = mid
		} else {
			left, before = mid, offset
		}
	}
	return left.Add(right.Sub(left) / 2), nil
}

func oppositionAt(epoch, event time.Time) (Opposition, error) {
	geometry, err := GeometryAt(event)
	if err != nil {
		return Opposition{}, err
	}
	return Opposition{
		EpochUTC: epoch.UTC(), EstimatedUTC: event.UTC().Round(time.Minute),
		EarthDaysUntil:  event.Sub(epoch).Hours() / 24,
		SolarElongation: geometry.SolarElongation, DistanceAU: geometry.DistanceAU,
		DistanceKM: geometry.DistanceKM, IlluminationPercent: geometry.IlluminationPercent,
	}, nil
}
