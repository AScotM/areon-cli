// SPDX-License-Identifier: GPL-3.0-or-later
package astro

import (
	"fmt"
	"time"
)

// Observation combines the independent time and orbital models.
type Observation struct {
	Model        string     `json:"model"`
	EpochUTC     time.Time  `json:"epoch_utc"`
	Time         SolarTime  `json:"martian_time"`
	Geometry     Geometry   `json:"geometry"`
	Opposition   Opposition `json:"next_opposition"`
	DailyTrendKM float64    `json:"earth_mars_distance_change_next_24h_km"`
}

func Observe(epoch time.Time, longitude float64) (Observation, error) {
	clock, err := MarsTime(epoch, longitude)
	if err != nil {
		return Observation{}, err
	}
	geometry, err := GeometryAt(epoch)
	if err != nil {
		return Observation{}, err
	}
	future, err := GeometryAt(epoch.Add(EarthDay))
	if err != nil {
		return Observation{}, err
	}
	opposition, err := NextOpposition(epoch)
	if err != nil {
		return Observation{}, err
	}
	return Observation{
		Model: Model, EpochUTC: epoch.UTC(), Time: clock,
		Geometry: geometry, Opposition: opposition,
		DailyTrendKM: future.DistanceKM - geometry.DistanceKM,
	}, nil
}

// ForecastRow is a compact, unit-explicit ephemeris record.
type ForecastRow struct {
	EpochUTC            time.Time `json:"epoch_utc"`
	DistanceAU          float64   `json:"distance_au"`
	DistanceKM          float64   `json:"distance_km"`
	DiameterArcseconds  float64   `json:"diameter_arcsec"`
	IlluminationPercent float64   `json:"illumination_percent"`
	PhaseAngle          float64   `json:"phase_angle_deg"`
	SolarElongation     float64   `json:"solar_elongation_deg"`
	LightMinutes        float64   `json:"light_time_minutes"`
	MarsSolDate         float64   `json:"mars_sol_date"`
	SolarLongitude      float64   `json:"solar_longitude_deg"`
	NorthSeason         string    `json:"north_season"`
	MTC                 string    `json:"mtc"`
	LMST                string    `json:"lmst"`
	LTST                string    `json:"ltst"`
}

// Forecast returns count rows at 24-hour Earth intervals, starting with epoch.
// Rows are evaluated independently and do not accumulate rounded-day errors.
func Forecast(epoch time.Time, longitude float64, count int) ([]ForecastRow, error) {
	if count < 1 || count > 366 {
		return nil, fmt.Errorf("forecast days must be between 1 and 366")
	}
	if err := ValidateLongitude(longitude); err != nil {
		return nil, err
	}
	rows := make([]ForecastRow, 0, count)
	for index := 0; index < count; index++ {
		at := epoch.Add(time.Duration(index) * EarthDay)
		g, err := GeometryAt(at)
		if err != nil {
			return nil, err
		}
		t, err := MarsTime(at, longitude)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ForecastRow{
			EpochUTC: at.UTC(), DistanceAU: g.DistanceAU, DistanceKM: g.DistanceKM,
			DiameterArcseconds: g.DiameterArcseconds, IlluminationPercent: g.IlluminationPercent,
			PhaseAngle: g.PhaseAngle, SolarElongation: g.SolarElongation, LightMinutes: g.LightMinutes,
			MarsSolDate: t.MarsSolDate, SolarLongitude: t.SolarLongitude, NorthSeason: t.NorthSeason,
			MTC: t.MTC, LMST: t.LMST, LTST: t.LTST,
		})
	}
	return rows, nil
}
