// SPDX-License-Identifier: GPL-3.0-or-later
// Package astro implements Areon's offline astronomical models.
//
// All calculations are approximate and geometric. The clock follows NASA
// Mars24; the orbital elements are from JPL SSD Table 1 (1800–2050).
package astro

import (
	"fmt"
	"math"
	"time"
)

const (
	Model    = "NASA Mars24 + JPL SSD Table 1 geometric approximation"
	AUKM     = 149597870.7
	LightKMS = 299792.458
	RadiusKM = 3389.5
	SolDays  = 1.0274912517
	EarthDay = 24 * time.Hour

	degreesToRadians = math.Pi / 180
)

// The interface permits an extra three years of orbital model coverage for
// forward predictions. The model itself is limited to 1972–2050.
var (
	observationStart = time.Date(1972, time.January, 1, 0, 0, 0, 0, time.UTC)
	observationEnd   = time.Date(2048, time.January, 1, 0, 0, 0, 0, time.UTC)
	modelEnd         = time.Date(2051, time.January, 1, 0, 0, 0, 0, time.UTC)
)

// ValidateObservation enforces the public input window.
func ValidateObservation(epoch time.Time) error {
	if epoch.Before(observationStart) || !epoch.Before(observationEnd) {
		return fmt.Errorf("observation date must be in 1972–2047 UTC")
	}
	return nil
}

// ValidateModel validates a date used internally for forecasts and events.
func ValidateModel(epoch time.Time) error {
	if epoch.Before(observationStart) || !epoch.Before(modelEnd) {
		return fmt.Errorf("date lies outside the 1972–2050 model window")
	}
	return nil
}

// ValidateLongitude accepts finite east-positive longitudes.
func ValidateLongitude(longitude float64) error {
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || math.Abs(longitude) > 180 {
		return fmt.Errorf("longitude must be finite and between -180 and +180 degrees east")
	}
	return nil
}

func wrap(value, period float64) float64 {
	result := math.Mod(value, period)
	if result < 0 {
		result += period
	}
	return result
}

func signedDegrees(value float64) float64 {
	return wrap(value+180, 360) - 180
}

func radians(degrees float64) float64 {
	return degrees * degreesToRadians
}

func degrees(rad float64) float64 {
	return rad / degreesToRadians
}

func sinDegrees(value float64) float64 {
	return math.Sin(radians(value))
}

func cosDegrees(value float64) float64 {
	return math.Cos(radians(value))
}

func clamp(value, lower, upper float64) float64 {
	return math.Max(lower, math.Min(upper, value))
}
