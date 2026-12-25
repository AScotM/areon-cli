// SPDX-License-Identifier: GPL-3.0-or-later
package cli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"areon-cli/internal/astro"
)

// Every JSON command includes its model descriptor. Units are explicit in
// field names, making the output suitable for scripts and analysis.
type clockReport struct {
	Model string          `json:"model"`
	Time  astro.SolarTime `json:"martian_time"`
}

type orbitReport struct {
	Model    string         `json:"model"`
	Geometry astro.Geometry `json:"geometry"`
}

type oppositionReport struct {
	Model      string           `json:"model"`
	Opposition astro.Opposition `json:"next_opposition"`
}

type forecastReport struct {
	Model         string              `json:"model"`
	StartEpochUTC time.Time           `json:"start_epoch_utc"`
	LongitudeEast float64             `json:"longitude_east_deg"`
	StepHours     int                 `json:"step_earth_hours"`
	Rows          []astro.ForecastRow `json:"rows"`
}

type seasonReport struct {
	Model                 string    `json:"model"`
	EpochUTC              time.Time `json:"epoch_utc"`
	SolarLongitude        float64   `json:"solar_longitude_deg"`
	NorthSeason           string    `json:"north_season"`
	SouthSeason           string    `json:"south_season"`
	SubsolarLatitude      float64   `json:"subsolar_latitude_deg"`
	SeasonAngularProgress float64   `json:"season_angular_progress_percent"`
}

func seasonFromClock(t astro.SolarTime) seasonReport {
	return seasonReport{astro.Model, t.EpochUTC, t.SolarLongitude, t.NorthSeason,
		t.SouthSeason, t.SubsolarLatitude, t.SeasonAngularProgress}
}

func outputJSON(out io.Writer, value any, pretty bool) error {
	encoder := json.NewEncoder(out)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(value)
}

func header(builder *strings.Builder, title string, epoch time.Time) {
	fmt.Fprintf(builder, "AREON / %s\n", title)
	fmt.Fprintln(builder, strings.Repeat("-", 60))
	fmt.Fprintf(builder, "UTC epoch             %s\n", epoch.UTC().Format(time.RFC3339))
	fmt.Fprintln(builder, "Model                 Geometric estimate (Mars24 / JPL SSD)")
	fmt.Fprintln(builder)
}

func field(builder *strings.Builder, label, pattern string, args ...any) {
	fmt.Fprintf(builder, "%-27s ", label)
	fmt.Fprintf(builder, pattern, args...)
	builder.WriteByte('\n')
}

func writeBlock(out io.Writer, builder *strings.Builder) error {
	_, err := io.WriteString(out, builder.String())
	return err
}

func section(builder *strings.Builder, title string) {
	fmt.Fprintf(builder, "\n%s\n", title)
	fmt.Fprintln(builder, strings.Repeat("-", len(title)))
}

func timeFields(builder *strings.Builder, t astro.SolarTime) {
	field(builder, "Mars Sol Date", "%.6f", t.MarsSolDate)
	field(builder, "MTC (Airy-0)", "%s", t.MTC)
	field(builder, "Longitude east", "%.4f°", t.LongitudeEast)
	field(builder, "LMST", "%s", t.LMST)
	field(builder, "LTST", "%s", t.LTST)
	field(builder, "Equation of time", "%+.3f Mars min", t.EquationOfTimeHours*60)
}

func seasonFields(builder *strings.Builder, t astro.SolarTime) {
	field(builder, "Solar longitude Ls", "%.3f°", t.SolarLongitude)
	field(builder, "Northern hemisphere", "%s", t.NorthSeason)
	field(builder, "Southern hemisphere", "%s", t.SouthSeason)
	field(builder, "Subsolar latitude", "%+.3f°", t.SubsolarLatitude)
	field(builder, "Season angular progress", "%.2f%% (angle, not time)", t.SeasonAngularProgress)
}

func geometryFields(builder *strings.Builder, g astro.Geometry) {
	field(builder, "Earth–Mars distance", "%.3f million km", g.DistanceKM/1e6)
	field(builder, "Distance (AU)", "%.6f AU", g.DistanceAU)
	field(builder, "Mars–Sun distance", "%.6f AU", g.Mars.DistanceFromSun)
	field(builder, "Illuminated disk", "%.3f%%", g.IlluminationPercent)
	field(builder, "Phase angle", "%.3f°", g.PhaseAngle)
	field(builder, "Solar elongation", "%.3f°", g.SolarElongation)
	field(builder, "Apparent diameter", "%.3f arcsec", g.DiameterArcseconds)
	field(builder, "One-way light time", "%.3f min", g.LightMinutes)
}

func oppositionFields(builder *strings.Builder, event astro.Opposition) {
	field(builder, "Estimated UTC", "%s", event.EstimatedUTC.Format("2006-01-02 15:04 UTC"))
	field(builder, "Earth days until", "%.3f", event.EarthDaysUntil)
	field(builder, "Distance at opposition", "%.6f AU / %.3f million km",
		event.DistanceAU, event.DistanceKM/1e6)
	field(builder, "Solar elongation", "%.3f°", event.SolarElongation)
	field(builder, "Disk illuminated", "%.3f%%", event.IlluminationPercent)
}

func reportObservation(out io.Writer, observation astro.Observation) error {
	var b strings.Builder
	header(&b, "MARTIAN OBSERVATORY", observation.EpochUTC)
	section(&b, "CHRONOMETRY")
	timeFields(&b, observation.Time)
	section(&b, "PLANETARY GEOMETRY")
	geometryFields(&b, observation.Geometry)
	field(&b, "Distance change / 24h", "%+.1f km", observation.DailyTrendKM)
	section(&b, "SEASONS")
	seasonFields(&b, observation.Time)
	section(&b, "NEXT OPPOSITION")
	oppositionFields(&b, observation.Opposition)
	fmt.Fprintln(&b, "\nTimes and positions are approximate; not a navigation ephemeris.")
	return writeBlock(out, &b)
}

func reportClock(out io.Writer, clock astro.SolarTime) error {
	var b strings.Builder
	header(&b, "MARTIAN CHRONOMETRY", clock.EpochUTC)
	timeFields(&b, clock)
	field(&b, "TT minus UTC", "%.3f Earth s", clock.TTMinusUTCSeconds)
	field(&b, "Mean sol duration", "%.10f Earth days", astro.SolDays)
	return writeBlock(out, &b)
}

func reportSeason(out io.Writer, clock astro.SolarTime) error {
	var b strings.Builder
	header(&b, "MARTIAN SEASON", clock.EpochUTC)
	seasonFields(&b, clock)
	fmt.Fprintln(&b, "\nLs=0° marks the northern spring equinox.")
	return writeBlock(out, &b)
}

func stateFields(b *strings.Builder, state astro.PlanetState) {
	field(b, "Heliocentric X", "%+.8f AU", state.Position.X)
	field(b, "Heliocentric Y", "%+.8f AU", state.Position.Y)
	field(b, "Heliocentric Z", "%+.8f AU", state.Position.Z)
	field(b, "Semimajor axis", "%.8f AU", state.Elements.SemiMajorAxis)
	field(b, "Eccentricity", "%.8f", state.Elements.Eccentricity)
	field(b, "Inclination", "%+.8f°", state.Elements.Inclination)
	field(b, "Mean longitude", "%.8f°", state.Elements.MeanLongitude)
	field(b, "Perihelion longitude", "%.8f°", state.Elements.PerihelionLongitude)
	field(b, "Ascending node", "%.8f°", state.Elements.AscendingNode)
	field(b, "Mean anomaly", "%.8f°", state.MeanAnomaly)
	field(b, "Eccentric anomaly", "%.8f°", state.EccentricAnomaly)
}

func reportOrbit(out io.Writer, geometry astro.Geometry, diagram bool) error {
	var b strings.Builder
	header(&b, "ORBITAL MECHANICS", geometry.EpochUTC)
	if diagram {
		grid, err := orbitDiagram(geometry)
		if err != nil {
			return err
		}
		b.WriteString(grid)
	}
	section(&b, "GEOMETRY")
	geometryFields(&b, geometry)
	section(&b, "EARTH–MOON BARYCENTRE (J2000)")
	stateFields(&b, geometry.Earth)
	section(&b, "MARS (J2000)")
	stateFields(&b, geometry.Mars)
	return writeBlock(out, &b)
}

func reportOpposition(out io.Writer, event astro.Opposition) error {
	var b strings.Builder
	header(&b, "NEXT GEOMETRIC OPPOSITION", event.EpochUTC)
	oppositionFields(&b, event)
	fmt.Fprintln(&b, "\nOpposition is longitude alignment, not necessarily closest approach.")
	fmt.Fprintln(&b, "The displayed UTC minute is an approximate geometric-model estimate.")
	return writeBlock(out, &b)
}

func reportForecast(out io.Writer, longitude float64, rows []astro.ForecastRow) error {
	if len(rows) == 0 {
		return fmt.Errorf("no forecast rows")
	}
	var b strings.Builder
	header(&b, "EPHEMERIS", rows[0].EpochUTC)
	fmt.Fprintf(&b, "%d rows · 24 Earth hours apart · longitude %+.4f° E\n\n", len(rows), longitude)
	table := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "UTC\tDIST AU\tDIAM ″\tLIT %\tLs °\tLIGHT min\tMTC")
	for _, row := range rows {
		fmt.Fprintf(table, "%s\t%.5f\t%.3f\t%.2f\t%.3f\t%.3f\t%s\n",
			row.EpochUTC.Format("2006-01-02 15:04"), row.DistanceAU,
			row.DiameterArcseconds, row.IlluminationPercent, row.SolarLongitude,
			row.LightMinutes, row.MTC)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(&b, "\nUse --json or --csv for complete records, including local solar clocks.")
	return writeBlock(out, &b)
}

func decimal(value float64) string {
	return strconv.FormatFloat(value, 'f', 8, 64)
}

// CSV is a stable, machine-readable schema with explicit unit suffixes.
func outputCSV(out io.Writer, longitude float64, rows []astro.ForecastRow) error {
	writer := csv.NewWriter(out)
	columns := []string{
		"epoch_utc", "longitude_east_deg", "distance_au", "distance_km",
		"diameter_arcsec", "illumination_percent", "phase_angle_deg",
		"solar_elongation_deg", "light_time_minutes", "mars_sol_date",
		"solar_longitude_deg", "north_season", "mtc", "lmst", "ltst",
	}
	if err := writer.Write(columns); err != nil {
		return err
	}
	for _, row := range rows {
		record := []string{
			row.EpochUTC.Format(time.RFC3339Nano), decimal(longitude), decimal(row.DistanceAU),
			decimal(row.DistanceKM), decimal(row.DiameterArcseconds), decimal(row.IlluminationPercent),
			decimal(row.PhaseAngle), decimal(row.SolarElongation), decimal(row.LightMinutes),
			decimal(row.MarsSolDate), decimal(row.SolarLongitude), row.NorthSeason,
			row.MTC, row.LMST, row.LTST,
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
