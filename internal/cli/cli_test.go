// SPDX-License-Identifier: GPL-3.0-or-later
package cli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

var testEpoch = time.Date(2026, time.December, 25, 6, 0, 0, 0, time.UTC)

func invoke(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	code := Run(ctx, args, &stdout, &stderr, func() time.Time { return testEpoch })
	return code, stdout.String(), stderr.String()
}

func success(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errOut := invoke(t, args...)
	if code != 0 || errOut != "" {
		t.Fatalf("areon %v: code %d, error %s", args, code, errOut)
	}
	return out
}

func TestClockNASAExample(t *testing.T) {
	out := success(t, "clock", "--date", "2000-01-06")
	if !strings.Contains(out, "23:59:39") || !strings.Contains(out, "23:38:54") {
		t.Fatalf("wrong reference clock: %s", out)
	}
}

func TestObservationDefaultAndJSON(t *testing.T) {
	text := success(t)
	if !strings.Contains(text, "144.895 million km") || !strings.Contains(text, "2027-02-19") {
		t.Fatalf("default command output differs: %s", text)
	}
	raw := success(t, "--json")
	var payload struct {
		EpochUTC time.Time `json:"epoch_utc"`
		Model    string    `json:"model"`
		Geometry struct {
			DistanceKM float64 `json:"earth_mars_distance_km"`
		} `json:"geometry"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.EpochUTC.Equal(testEpoch) || payload.Model == "" ||
		payload.Geometry.DistanceKM < 144e6 || payload.Geometry.DistanceKM > 146e6 {
		t.Fatalf("wrong JSON observation: %+v", payload)
	}
}

func TestEpochTimezoneConversion(t *testing.T) {
	out := success(t, "clock", "--date", "2026-12-25T08:00:00+02:00", "--json")
	var payload clockReport
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Time.EpochUTC.Equal(testEpoch) {
		t.Fatalf("offset timestamp not converted to UTC: %s", payload.Time.EpochUTC)
	}
}

func TestOrbitAndDiagram(t *testing.T) {
	out := success(t, "orbit", "--diagram")
	for _, expected := range []string{"J2000 ECLIPTIC PROJECTION", "* Sun", "Heliocentric X", "Eccentricity", "MARS (J2000)"} {
		if !strings.Contains(out, expected) {
			t.Errorf("orbit report missing %q", expected)
		}
	}
	raw := success(t, "orbit", "--format", "json")
	var payload orbitReport
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Geometry.Mars.Position.Norm() < 1.37 || payload.Geometry.Earth.Position.Norm() > 1.02 {
		t.Errorf("orbit JSON invalid: %+v", payload)
	}
}

func TestSeasonAndOppositionCommands(t *testing.T) {
	season := success(t, "season", "--date", "2000-01-06", "--json")
	var sr seasonReport
	if err := json.Unmarshal([]byte(season), &sr); err != nil {
		t.Fatal(err)
	}
	if sr.NorthSeason != "Winter" || sr.SouthSeason != "Summer" {
		t.Errorf("wrong season: %+v", sr)
	}
	raw := success(t, "opposition", "--json")
	var event oppositionReport
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		t.Fatal(err)
	}
	if event.Opposition.EstimatedUTC.Format("2006-01-02") != "2027-02-19" {
		t.Fatal("wrong event date")
	}
}

func TestForecastCSVAndJSON(t *testing.T) {
	raw := success(t, "forecast", "--days", "30", "--longitude", "-70", "--csv")
	reader := csv.NewReader(strings.NewReader(raw))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 31 || len(records[0]) != 15 {
		t.Fatalf("incorrect CSV dimensions: %d x %d", len(records), len(records[0]))
	}
	if records[0][0] != "epoch_utc" || records[0][1] != "longitude_east_deg" ||
		records[1][0] != "2026-12-25T06:00:00Z" || records[30][0] != "2027-01-23T06:00:00Z" {
		t.Fatalf("unexpected CSV schema or epochs: %v", records)
	}
	output := success(t, "forecast", "--days", "3", "--format", "json")
	var report forecastReport
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Rows) != 3 || report.StepHours != 24 ||
		report.Rows[2].EpochUTC.Sub(report.Rows[0].EpochUTC) != 48*time.Hour {
		t.Fatalf("unexpected JSON forecast: %+v", report)
	}
}

func TestWatchNDJSONAndFiniteSamples(t *testing.T) {
	out := success(t, "clock", "--watch", "--interval", "100ms", "--samples", "2", "--json")
	decoder := json.NewDecoder(strings.NewReader(out))
	for sample := 0; sample < 2; sample++ {
		var report clockReport
		if err := decoder.Decode(&report); err != nil {
			t.Fatal(err)
		}
		if report.Time.MTC == "" || report.Model == "" {
			t.Errorf("incomplete NDJSON record: %+v", report)
		}
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("expected exactly two records, got %v", err)
	}
}

func TestWatchCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	code := Run(ctx, []string{"clock", "--watch"}, &stdout, &stderr,
		func() time.Time { return testEpoch })
	if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("cancelled watch did not stop cleanly: %d %q %q", code, stdout.String(), stderr.String())
	}
}

func TestInvalidArguments(t *testing.T) {
	cases := [][]string{
		{"unknown"},
		{"now", "--date", "2026-02-30"},
		{"now", "--date", "2048-01-01"},
		{"now", "--date", "1970-01-01"},
		{"now", "--longitude", "NaN"},
		{"now", "--longitude", "181"},
		{"now", "--format", "csv"},
		{"now", "--format", "text", "--json"},
		{"clock", "--watch", "--date", "2026-12-25"},
		{"clock", "--interval", "2s"},
		{"clock", "--watch", "--interval", "10ms"},
		{"clock", "--watch", "--samples", "-1"},
		{"orbit", "--diagram", "--json"},
		{"forecast", "--days", "367"},
		{"forecast", "--days", "0"},
		{"forecast", "--json", "--csv"},
		{"forecast", "unexpected"},
		{"clock", "--inexistent"},
		{"version", "unexpected"},
	}
	for _, args := range cases {
		code, out, errOut := invoke(t, args...)
		if code != 2 || out != "" || errOut == "" {
			t.Errorf("%v: expected usage error on stderr only, got %d %q %q", args, code, out, errOut)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated output failure")
}

func TestOutputFailure(t *testing.T) {
	var stderr bytes.Buffer
	got := Run(context.Background(), []string{"now", "--json"}, failingWriter{}, &stderr,
		func() time.Time { return testEpoch })
	if got != 1 || !strings.Contains(stderr.String(), "simulated output failure") {
		t.Errorf("output failure not propagated: %d %q", got, stderr.String())
	}
}

func TestVersionAndHelp(t *testing.T) {
	if out := success(t, "version"); out != "areon-cli "+Version+"\n" {
		t.Errorf("wrong version output %q", out)
	}
	if !strings.Contains(success(t, "help"), "forecast") {
		t.Fatal("general help missing forecast")
	}
	if !strings.Contains(success(t, "help", "clock"), "watch") {
		t.Fatal("clock help missing watch")
	}
}
