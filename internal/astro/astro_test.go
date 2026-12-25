// SPDX-License-Identifier: GPL-3.0-or-later
package astro

import (
	"math"
	"testing"
	"time"
)

func utc(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC)
}

func nearly(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tolerance {
		t.Errorf("got %.12f, want %.12f ± %.12f", got, want, tolerance)
	}
}

// Source: NASA GISS Mars24 worked example, Jan 6 2000, at 00:00 UTC.
func TestMars24ReferenceEpoch(t *testing.T) {
	clock, err := MarsTime(utc(2000, time.January, 6, 0, 0, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	if clock.MTC != "23:59:39" || clock.LTST != "23:38:54" {
		t.Fatalf("NASA example mismatch: MTC=%s LTST=%s", clock.MTC, clock.LTST)
	}
	nearly(t, clock.MarsSolDate, 44795.9997604, 0.000001)
	nearly(t, clock.SolarLongitude, 277.18758, 0.00005)
	nearly(t, clock.SubsolarLatitude, -25.22825, 0.00005)
	nearly(t, clock.EquationOfTimeHours, -0.34585, 0.00001)
	if clock.NorthSeason != "Winter" || clock.SouthSeason != "Summer" {
		t.Errorf("unexpected seasons: %s / %s", clock.NorthSeason, clock.SouthSeason)
	}
}

// Spirit reference midnight: NASA uses 184.702° west, equivalent to
// 175.298° east in Areon's convention.
func TestMars24SpiritReference(t *testing.T) {
	clock, err := MarsTime(utc(2004, time.January, 3, 13, 46, 31), 175.298)
	if err != nil {
		t.Fatal(err)
	}
	if math.Min(clock.LTSTHours, 24-clock.LTSTHours) > 1.0/3600 {
		t.Fatalf("expected midnight, got %s", clock.LTST)
	}
}

func TestLeapSecondBoundaries(t *testing.T) {
	cases := []struct {
		epoch time.Time
		want  float64
	}{
		{utc(1972, time.January, 1, 0, 0, 0), 42.184},
		{utc(2000, time.January, 6, 0, 0, 0), 64.184},
		{utc(2016, time.December, 31, 23, 59, 59), 68.184},
		{utc(2017, time.January, 1, 0, 0, 0), 69.184},
	}
	for _, tc := range cases {
		got, err := TTOffset(tc.epoch)
		if err != nil {
			t.Fatal(err)
		}
		nearly(t, got, tc.want, 1e-10)
	}
}

func TestOneSolAdvancesMSD(t *testing.T) {
	start := utc(2026, time.December, 25, 6, 0, 0)
	a, err := MarsTime(start, 0)
	if err != nil {
		t.Fatal(err)
	}
	sol := float64(EarthDay) * SolDays
	b, err := MarsTime(start.Add(time.Duration(sol)), 0)
	if err != nil {
		t.Fatal(err)
	}
	nearly(t, b.MarsSolDate-a.MarsSolDate, 1, 1e-8)
}

func TestLongitudeAndClockWrapping(t *testing.T) {
	at := utc(2026, time.December, 25, 6, 0, 0)
	base, _ := MarsTime(at, 0)
	east, _ := MarsTime(at, 45)
	west, _ := MarsTime(at, -45)
	nearly(t, east.LMSTHours, wrap(base.MTCHours+3, 24), 1e-10)
	nearly(t, west.LMSTHours, wrap(base.MTCHours-3, 24), 1e-10)
	for _, bad := range []float64{181, -181, math.NaN(), math.Inf(1)} {
		if _, err := MarsTime(at, bad); err == nil {
			t.Errorf("invalid longitude accepted: %v", bad)
		}
	}
	if FormatClock(23.999999) != "00:00:00" || FormatClock(-1) != "23:00:00" {
		t.Error("clock wrapping failed")
	}
}

func TestKeplerEquation(t *testing.T) {
	for _, eccentricity := range []float64{0, .017, .094, .6, .95} {
		for _, mean := range []float64{-30, -3, -1, 0, 1, 3, 30} {
			e, err := SolveKepler(mean, eccentricity)
			if err != nil {
				t.Fatal(err)
			}
			nearly(t, e-eccentricity*math.Sin(e), mean, 1e-10)
		}
	}
	for _, invalid := range []float64{-1, 1, math.NaN()} {
		if _, err := SolveKepler(1, invalid); err == nil {
			t.Errorf("invalid eccentricity accepted: %v", invalid)
		}
	}
}

func TestGeometryParityWithAreonWeb(t *testing.T) {
	g, err := GeometryAt(utc(2026, time.December, 25, 6, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	// The original Areon web model at the same fixed UTC epoch.
	nearly(t, g.DistanceAU, 0.9685625155277826, 1e-10)
	nearly(t, g.DistanceKM, 144894889.96279195, 0.1)
	nearly(t, g.IlluminationPercent, 91.93118229151726, 1e-8)
	nearly(t, g.DiameterArcseconds, 9.65023074337308, 1e-8)
	nearly(t, g.LightMinutes, 8.05528881154575, 1e-8)
	nearly(t, g.Mars.Position.Z, 0.051372999168186974, 1e-10)
}

func TestOrbitalPathAndPhysicalBounds(t *testing.T) {
	at := utc(2026, time.December, 25, 0, 0, 0)
	path, err := OrbitPath(Mars, at, 240)
	if err != nil {
		t.Fatal(err)
	}
	if len(path) != 241 {
		t.Fatalf("unexpected path size: %d", len(path))
	}
	nearly(t, path[0].Subtract(path[len(path)-1]).Norm(), 0, 1e-12)
	for _, point := range path {
		if point.Norm() < 1.37 || point.Norm() > 1.68 {
			t.Errorf("Mars orbit radius implausible: %f", point.Norm())
		}
	}
	for year := 1972; year <= 2047; year += 5 {
		for month := time.January; month <= time.December; month++ {
			g, err := GeometryAt(utc(year, month, 15, 0, 0, 0))
			if err != nil {
				t.Fatal(err)
			}
			if g.DistanceAU < .35 || g.DistanceAU > 2.7 ||
				g.IlluminationPercent < 80 || g.IlluminationPercent > 100 ||
				g.DiameterArcseconds < 3 || g.DiameterArcseconds > 27 ||
				g.LightMinutes < 2 || g.LightMinutes > 23 {
				t.Fatalf("geometry outside physical bounds: %v", g)
			}
			nearly(t, g.DistanceAU*AUKM, g.DistanceKM, 1e-5)
		}
	}
}

func TestOppositionSearchAndConjunctionRejection(t *testing.T) {
	epoch := utc(2026, time.December, 25, 0, 0, 0)
	event, err := NextOpposition(epoch)
	if err != nil {
		t.Fatal(err)
	}
	if event.EstimatedUTC.Format("2006-01-02") != "2027-02-19" {
		t.Fatalf("unexpected event: %s", event.EstimatedUTC)
	}
	offset, err := OppositionOffset(event.EstimatedUTC)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(offset) > .002 || event.SolarElongation < 170 {
		t.Fatalf("not an opposition: offset %.4f, elongation %.2f", offset, event.SolarElongation)
	}
	subsequent, err := NextOpposition(event.EstimatedUTC.Add(EarthDay))
	if err != nil {
		t.Fatal(err)
	}
	days := subsequent.EstimatedUTC.Sub(event.EstimatedUTC).Hours() / 24
	if days < 700 || days > 900 {
		t.Fatalf("implausible synodic interval %.1f days", days)
	}
}

func TestForecastAndSupportWindow(t *testing.T) {
	start := utc(2047, time.December, 31, 23, 59, 59)
	rows, err := Forecast(start, -133.8, 366)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 366 || !rows[0].EpochUTC.Equal(start) ||
		rows[len(rows)-1].EpochUTC.Sub(start) != 365*EarthDay {
		t.Fatal("forecast intervals or row count are incorrect")
	}
	if rows[0].LMST == rows[0].MTC {
		t.Fatal("expected longitude-specific mean clock")
	}
	if _, err := NextOpposition(start); err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{0, -1, 367} {
		if _, err := Forecast(start, 0, count); err == nil {
			t.Errorf("invalid forecast length accepted: %d", count)
		}
	}
	for _, epoch := range []time.Time{utc(1971, time.December, 31, 0, 0, 0), utc(2048, time.January, 1, 0, 0, 0)} {
		if ValidateObservation(epoch) == nil {
			t.Errorf("out-of-range observation accepted: %s", epoch)
		}
	}
	if _, err := Position(Body("pluto"), start); err == nil {
		t.Error("unknown body accepted")
	}
}
