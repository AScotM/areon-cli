// SPDX-License-Identifier: GPL-3.0-or-later
// Package cli contains Areon-CLI's command parser and terminal reports.
// It deliberately depends only on the Go standard library.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"areon-cli/internal/astro"
)

const Version = "1.0.0"

const usage = `Areon-CLI 1.0.0 — Martian observatory

Usage:
  areon [command] [options]

Commands:
  now          Complete Earth–Mars observation (default)
  clock        Mars coordinated, local mean and true solar time
  orbit        Heliocentric position, orbital elements and geometry
  season       Solar longitude and hemispheric seasons
  opposition   Estimated next geometric opposition
  forecast     Multi-day ephemeris, at 24-hour Earth intervals
  version      Print release version
  help         Show this message or help for a command

Options:
  --date EPOCH           UTC YYYY-MM-DD or RFC3339; defaults to now
  --format text|json     Output format (forecast also accepts csv)
  --json                 Shorthand for --format json
  --longitude DEG        East-positive longitude, -180 to +180
                         (now, clock, forecast)
  --diagram              ASCII orbital projection (orbit, text only)
  --days N               Forecast row count, 1..366 (default 7)
  --csv                  Forecast CSV shorthand
  --watch                Stream the live Martian clock (clock)
  --interval DURATION    Clock refresh interval (default 1s)
  --samples N            Stop watch mode after N samples (0 = unlimited)

Examples:
  areon now
  areon now --date 2027-02-19 --json
  areon clock --watch --longitude -133.8
  areon orbit --diagram
  areon season --date 2026-12-25
  areon opposition
  areon forecast --days 30 --csv > ephemeris.csv

Approximate geometric model. Observation epochs: 1972–2047 UTC.
All computations are local; no API, network or configuration required.
`

type options struct {
	date      string
	format    string
	json      bool
	csv       bool
	longitude float64
	days      int
	diagram   bool
	watch     bool
	interval  time.Duration
	samples   int
}

// parseDate accepts ISO dates, RFC3339 timestamps, or timezone-less ISO
// times interpreted explicitly as UTC. An omitted date uses the injected clock.
func parseDate(value string, now func() time.Time) (time.Time, error) {
	if value == "" {
		return now().UTC(), nil
	}
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid epoch %q; use YYYY-MM-DD or RFC3339 (UTC or offset)", value)
}

func newFlags(command string, out io.Writer, cfg *options) *flag.FlagSet {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(out)
	flags.StringVar(&cfg.date, "date", "", "observation epoch (UTC or RFC3339)")
	flags.StringVar(&cfg.format, "format", "text", "output format: text, json (forecast: csv)")
	flags.BoolVar(&cfg.json, "json", false, "output JSON")

	if command == "now" || command == "clock" || command == "forecast" {
		flags.Float64Var(&cfg.longitude, "longitude", 0, "east-positive longitude (-180..180)")
	}
	if command == "forecast" {
		flags.IntVar(&cfg.days, "days", 7, "number of forecast rows (1..366)")
		flags.BoolVar(&cfg.csv, "csv", false, "output CSV")
	}
	if command == "orbit" {
		flags.BoolVar(&cfg.diagram, "diagram", false, "draw a schematic ASCII orbit projection")
	}
	if command == "clock" {
		flags.BoolVar(&cfg.watch, "watch", false, "stream the live Martian clock")
		flags.DurationVar(&cfg.interval, "interval", time.Second, "watch sample interval")
		flags.IntVar(&cfg.samples, "samples", 0, "watch sample count; 0 means unlimited")
	}

	flags.Usage = func() {
		fmt.Fprintf(out, "Usage: areon %s [options]\n\n", command)
		flags.PrintDefaults()
	}
	return flags
}

func validateOptions(command string, flags *flag.FlagSet, cfg *options) error {
	explicit := make(map[string]bool)
	flags.Visit(func(item *flag.Flag) { explicit[item.Name] = true })

	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional argument %q", flags.Arg(0))
	}
	if cfg.json && cfg.csv {
		return fmt.Errorf("--json and --csv cannot be combined")
	}
	if cfg.json {
		if explicit["format"] && cfg.format != "json" {
			return fmt.Errorf("--json conflicts with --format=%s", cfg.format)
		}
		cfg.format = "json"
	}
	if cfg.csv {
		if explicit["format"] && cfg.format != "csv" {
			return fmt.Errorf("--csv conflicts with --format=%s", cfg.format)
		}
		cfg.format = "csv"
	}
	switch cfg.format {
	case "text", "json":
	case "csv":
		if command != "forecast" {
			return fmt.Errorf("CSV output is available only for forecast")
		}
	default:
		return fmt.Errorf("unknown output format %q", cfg.format)
	}

	if err := astro.ValidateLongitude(cfg.longitude); err != nil {
		return err
	}
	if cfg.diagram && cfg.format != "text" {
		return fmt.Errorf("--diagram requires text output")
	}
	if command == "forecast" && (cfg.days < 1 || cfg.days > 366) {
		return fmt.Errorf("--days must be between 1 and 366")
	}
	if command == "clock" {
		if cfg.watch {
			if cfg.date != "" {
				return fmt.Errorf("--watch requires a live epoch; remove --date")
			}
			if cfg.interval < 100*time.Millisecond || cfg.interval > time.Hour {
				return fmt.Errorf("--interval must be between 100ms and 1h")
			}
			if cfg.samples < 0 {
				return fmt.Errorf("--samples cannot be negative")
			}
		} else if explicit["interval"] || explicit["samples"] {
			return fmt.Errorf("--interval and --samples require --watch")
		}
	}
	return nil
}

func isCommand(value string) bool {
	switch value {
	case "now", "clock", "orbit", "season", "opposition", "forecast":
		return true
	}
	return false
}

// Run executes one CLI invocation. The injected wall clock makes both normal
// commands and watch mode deterministically testable. Exit codes: 0 success,
// 1 computational/I/O error, 2 malformed invocation.
func Run(ctx context.Context, args []string, out, errOut io.Writer, now func() time.Time) int {
	command := "now"
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			if len(args) == 1 {
				return writeHelp(out, errOut)
			}
			if args[0] == "help" && len(args) == 2 && isCommand(args[1]) {
				var cfg options
				newFlags(args[1], out, &cfg).Usage()
				return 0
			}
			fmt.Fprintln(errOut, "areon: unknown help topic")
			return 2
		case "version", "--version", "-v":
			if len(args) != 1 {
				fmt.Fprintln(errOut, "areon: version accepts no options")
				return 2
			}
			_, err := fmt.Fprintf(out, "areon-cli %s\n", Version)
			if err != nil {
				fmt.Fprintln(errOut, "areon:", err)
				return 1
			}
			return 0
		default:
			if !strings.HasPrefix(args[0], "-") {
				command, args = args[0], args[1:]
			}
		}
	}
	if !isCommand(command) {
		fmt.Fprintf(errOut, "areon: unknown command %q; try 'areon help'\n", command)
		return 2
	}

	var cfg options
	// Separate help from errors so scripts get clean stdout.
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			newFlags(command, out, &cfg).Usage()
			return 0
		}
	}
	flags := newFlags(command, errOut, &cfg)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if err := validateOptions(command, flags, &cfg); err != nil {
		fmt.Fprintln(errOut, "areon:", err)
		return 2
	}

	epoch, err := parseDate(cfg.date, now)
	if err == nil {
		err = astro.ValidateObservation(epoch)
	}
	if err != nil {
		fmt.Fprintln(errOut, "areon:", err)
		return 2
	}

	if command == "clock" && cfg.watch {
		err = watchClock(ctx, out, cfg, now)
	} else {
		err = execute(command, epoch, cfg, out)
	}
	if err != nil {
		fmt.Fprintln(errOut, "areon:", err)
		return 1
	}
	return 0
}

func writeHelp(out, errOut io.Writer) int {
	if _, err := io.WriteString(out, usage); err != nil {
		fmt.Fprintln(errOut, "areon:", err)
		return 1
	}
	return 0
}

func execute(command string, epoch time.Time, cfg options, out io.Writer) error {
	switch command {
	case "now":
		observation, err := astro.Observe(epoch, cfg.longitude)
		if err != nil {
			return err
		}
		if cfg.format == "json" {
			return outputJSON(out, observation, true)
		}
		return reportObservation(out, observation)
	case "clock":
		clock, err := astro.MarsTime(epoch, cfg.longitude)
		if err != nil {
			return err
		}
		if cfg.format == "json" {
			return outputJSON(out, clockReport{astro.Model, clock}, true)
		}
		return reportClock(out, clock)
	case "orbit":
		geometry, err := astro.GeometryAt(epoch)
		if err != nil {
			return err
		}
		if cfg.format == "json" {
			return outputJSON(out, orbitReport{astro.Model, geometry}, true)
		}
		return reportOrbit(out, geometry, cfg.diagram)
	case "season":
		clock, err := astro.MarsTime(epoch, 0)
		if err != nil {
			return err
		}
		if cfg.format == "json" {
			return outputJSON(out, seasonFromClock(clock), true)
		}
		return reportSeason(out, clock)
	case "opposition":
		event, err := astro.NextOpposition(epoch)
		if err != nil {
			return err
		}
		if cfg.format == "json" {
			return outputJSON(out, oppositionReport{astro.Model, event}, true)
		}
		return reportOpposition(out, event)
	case "forecast":
		rows, err := astro.Forecast(epoch, cfg.longitude, cfg.days)
		if err != nil {
			return err
		}
		switch cfg.format {
		case "json":
			report := forecastReport{astro.Model, epoch.UTC(), cfg.longitude, 24, rows}
			return outputJSON(out, report, true)
		case "csv":
			return outputCSV(out, cfg.longitude, rows)
		default:
			return reportForecast(out, cfg.longitude, rows)
		}
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}
