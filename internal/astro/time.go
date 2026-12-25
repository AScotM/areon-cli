// SPDX-License-Identifier: GPL-3.0-or-later
package astro

import (
	"fmt"
	"math"
	"time"
)

// leapSecond stores the UTC midnight at which a TAI–UTC offset took effect.
type leapSecond struct {
	year, month, day, offset int
}

// Latest included leap second: 2017-01-01. Future leap seconds are unknown.
// Update this table when later leap seconds are introduced.
var leapSeconds = []leapSecond{
	{1972, 1, 1, 10}, {1972, 7, 1, 11}, {1973, 1, 1, 12},
	{1974, 1, 1, 13}, {1975, 1, 1, 14}, {1976, 1, 1, 15},
	{1977, 1, 1, 16}, {1978, 1, 1, 17}, {1979, 1, 1, 18},
	{1980, 1, 1, 19}, {1981, 7, 1, 20}, {1982, 7, 1, 21},
	{1983, 7, 1, 22}, {1985, 7, 1, 23}, {1988, 1, 1, 24},
	{1990, 1, 1, 25}, {1991, 1, 1, 26}, {1992, 7, 1, 27},
	{1993, 7, 1, 28}, {1994, 7, 1, 29}, {1996, 1, 1, 30},
	{1997, 7, 1, 31}, {1999, 1, 1, 32}, {2006, 1, 1, 33},
	{2009, 1, 1, 34}, {2012, 7, 1, 35}, {2015, 7, 1, 36},
	{2017, 1, 1, 37},
}

type perturbation struct {
	amplitude, period, phase float64
}

// Periodic perturbations in the NASA Mars24 solar longitude model.
var perturbations = []perturbation{
	{0.0071, 2.2353, 49.409},
	{0.0057, 2.7543, 168.173},
	{0.0039, 1.1177, 191.837},
	{0.0037, 15.7866, 21.736},
	{0.0021, 2.1354, 15.704},
	{0.0020, 2.4694, 95.528},
	{0.0018, 32.8493, 49.095},
}

// TTOffset returns TT minus UTC in SI seconds.
func TTOffset(epoch time.Time) (float64, error) {
	if err := ValidateModel(epoch); err != nil {
		return 0, err
	}
	offset := 10
	for _, leap := range leapSeconds {
		effective := time.Date(leap.year, time.Month(leap.month), leap.day, 0, 0, 0, 0, time.UTC)
		if epoch.Before(effective) {
			break
		}
		offset = leap.offset
	}
	return float64(offset) + 32.184, nil
}

// JulianTT converts an instant to a Julian date in terrestrial time.
func JulianTT(epoch time.Time) (float64, error) {
	offset, err := TTOffset(epoch)
	if err != nil {
		return 0, err
	}
	unixSeconds := float64(epoch.Unix()) + float64(epoch.Nanosecond())/1e9
	julianUTC := 2440587.5 + unixSeconds/86400
	return julianUTC + offset/86400, nil
}

// SolarTime contains all Martian time and season measurements for an instant.
// Hours use the 24-hour Martian clock, not a duration in Earth hours.
type SolarTime struct {
	EpochUTC              time.Time `json:"epoch_utc"`
	LongitudeEast         float64   `json:"longitude_east_deg"`
	MarsSolDate           float64   `json:"mars_sol_date"`
	MTCHours              float64   `json:"mtc_hours"`
	MTC                   string    `json:"mtc"`
	LMSTHours             float64   `json:"lmst_hours"`
	LMST                  string    `json:"lmst"`
	LTSTHours             float64   `json:"ltst_hours"`
	LTST                  string    `json:"ltst"`
	SolarLongitude        float64   `json:"solar_longitude_deg"`
	EquationOfTimeHours   float64   `json:"equation_of_time_mars_hours"`
	SubsolarLatitude      float64   `json:"subsolar_latitude_deg"`
	NorthSeason           string    `json:"north_season"`
	SouthSeason           string    `json:"south_season"`
	SeasonAngularProgress float64   `json:"season_angular_progress_percent"`
	TTMinusUTCSeconds     float64   `json:"tt_minus_utc_seconds"`
}

// FormatClock rounds a cyclic Martian hour value to a displayed second.
func FormatClock(hours float64) string {
	total := int(wrap(math.Round(hours*3600), 86400))
	return fmt.Sprintf("%02d:%02d:%02d", total/3600, total/60%60, total%60)
}

// MarsTime evaluates the NASA GISS Mars24 algorithm documented on
// https://www.giss.nasa.gov/tools/mars24/help/algorithm.html.
func MarsTime(epoch time.Time, longitude float64) (SolarTime, error) {
	if err := ValidateLongitude(longitude); err != nil {
		return SolarTime{}, err
	}
	jd, err := JulianTT(epoch)
	if err != nil {
		return SolarTime{}, err
	}
	days := jd - 2451545.0
	meanAnomaly := wrap(19.3871+0.52402073*days, 360)
	meanSun := wrap(270.3871+0.524038496*days, 360)

	periodicCorrection := 0.0
	for _, term := range perturbations {
		periodicCorrection += term.amplitude * cosDegrees(0.985626*days/term.period+term.phase)
	}

	equationOfCenter := (10.691+3e-7*days)*sinDegrees(meanAnomaly) +
		0.623*sinDegrees(2*meanAnomaly) +
		0.050*sinDegrees(3*meanAnomaly) +
		0.005*sinDegrees(4*meanAnomaly) +
		0.0005*sinDegrees(5*meanAnomaly) +
		periodicCorrection

	ls := wrap(meanSun+equationOfCenter, 360)
	equationOfTime := (2.861*sinDegrees(2*ls) -
		0.071*sinDegrees(4*ls) +
		0.002*sinDegrees(6*ls) - equationOfCenter) / 15

	msd := (jd-2451549.5)/SolDays + 44796.0 - 0.0009626
	mtc := wrap(msd, 1) * 24
	lmst := wrap(mtc+longitude/15, 24)
	ltst := wrap(lmst+equationOfTime, 24)
	season := int(ls / 90)
	north := [...]string{"Spring", "Summer", "Autumn", "Winter"}
	south := [...]string{"Autumn", "Winter", "Spring", "Summer"}
	offset, err := TTOffset(epoch)
	if err != nil {
		return SolarTime{}, err
	}

	return SolarTime{
		EpochUTC: epoch.UTC(), LongitudeEast: longitude,
		MarsSolDate: msd, MTCHours: mtc, MTC: FormatClock(mtc),
		LMSTHours: lmst, LMST: FormatClock(lmst),
		LTSTHours: ltst, LTST: FormatClock(ltst),
		SolarLongitude: ls, EquationOfTimeHours: equationOfTime,
		SubsolarLatitude: degrees(math.Asin(0.42565*sinDegrees(ls))) + 0.25*sinDegrees(ls),
		NorthSeason:      north[season], SouthSeason: south[season],
		SeasonAngularProgress: wrap(ls, 90) / 90 * 100,
		TTMinusUTCSeconds:     offset,
	}, nil
}
