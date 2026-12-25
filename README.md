# Areon-CLI — Martian Observatory

**Release:** 1.0.0  
**Language:** Go 1.27  
**License:** GPL-3.0-or-later  
**Target:** Linux terminals, including Fedora Workstation, Fedora Server and Rawhide.

Areon-CLI is a native command-line observatory for Martian solar time and
Earth–Mars orbital geometry. It is an independent Go implementation of the
scientific model used by the Areon web observatory.

The program is deliberately offline: no API, database, network request,
configuration file, external ephemeris library or third-party Go module.

## Build and run

Requires Go 1.27 or later. On a Fedora machine with an installed Go 1.27 toolchain:

```bash
go version
go build -trimpath -o areon .
./areon now
```

Or run without installing:

```bash
go run . now
go run . clock --watch
```

For a reproducible build without VCS metadata, suitable for an extracted
release archive:

```bash
make build
./areon version
```

The Makefile builds a standalone Linux binary with CGO disabled. Installing
it system-wide is optional:

```bash
sudo make install
```

For a user-level installation, run `make install PREFIX="$HOME/.local"`
instead, then ensure that `$HOME/.local/bin` is on your PATH.

## Command reference

| Command | Description |
|---|---|
| `areon` or `areon now` | Complete planetary observation and next opposition |
| `areon clock` | Mars Sol Date, MTC, LMST and LTST |
| `areon clock --watch` | Streaming live clock; Ctrl+C to stop |
| `areon orbit` | J2000 Cartesian coordinates, elements and geometry |
| `areon orbit --diagram` | ASCII projection of Earth and Mars orbits |
| `areon season` | Solar longitude, hemispheric seasons and subsolar latitude |
| `areon opposition` | Estimated next geometric opposition |
| `areon forecast --days 30` | Thirty daily ephemeris rows |
| `areon version` | Software version |
| `areon help` | Complete usage |

Command-specific help:

```bash
./areon help clock
./areon forecast --help
```

### Time simulation

The default epoch is the machine's current UTC time. Use `--date` to reconstruct
or explore an epoch, with no external service.

```bash
./areon now --date 2027-02-19
./areon clock --date 2000-01-06T00:00:00Z
./areon now --date 2026-12-25T08:00:00+02:00
```

Date-only values refer to midnight UTC. Timezone-less ISO timestamps are
also interpreted as UTC. RFC3339 offsets are converted to UTC.
Supported input window: 1972-01-01 through 2047-12-31 (inclusive).

### Martian surface time

Longitude is east-positive, between -180 and +180 degrees. The prime meridian
(Airy-0) is the default.

```bash
./areon clock --longitude -133.8
./areon now --longitude -70 --date 2026-12-25
./areon clock --watch --longitude -133.8 --interval 1s
```

The clock uses 24 **Martian** hours per sol; these are not SI Earth-hour
intervals. LMST is local mean solar time; LTST is local true solar time.

### Automation and export

All data commands support `--json` (equivalent to `--format json`).
Forecast also supports `--csv` or `--format csv`.

```bash
./areon now --json
./areon orbit --json
./areon forecast --days 30 --json > ephemeris.json
./areon forecast --days 30 --longitude -70 --csv > ephemeris.csv
./areon clock --watch --json --interval 2s --samples 5
```

Watch mode emits one record immediately, followed by one per interval.
The stream is newline-delimited JSON when `--json` is used. It is never
interspersed with progress text or ANSI cursor sequences, so files and pipes
remain usable. Use `--samples 0` for unlimited streaming; this is the default.
Allowed intervals: 100ms through 1h. A fixed date and watch mode are mutually
exclusive.

The forecast includes the starting epoch and samples at exact 24-hour
**Earth** intervals. Row counts must be between 1 and 366. The CSV schema
names units explicitly; the JSON includes the scientific model descriptor.

Exit codes:

- 0: successful invocation, including an intentionally stopped watch stream.
- 1: computational or output failure.
- 2: invalid command, option or observation epoch.

### Fixed-epoch example

```text
$ ./areon now --date 2026-12-25T06:00:00Z

AREON / MARTIAN OBSERVATORY
------------------------------------------------------------
UTC epoch             2026-12-25T06:00:00Z
Model                 Geometric estimate (Mars24 / JPL SSD)

Mars Sol Date               54382.699444
MTC (Airy-0)                16:47:12
Earth–Mars distance         144.895 million km
Illuminated disk            91.931%
Apparent diameter           9.650 arcsec
One-way light time          8.055 min
Northern hemisphere         Spring
Estimated opposition UTC    2027-02-19 15:43 UTC
```

This excerpt illustrates a deterministic epoch, not current live telemetry.

## Source layout

```text
areon-cli-1.0.0/
├── main.go
├── go.mod
├── internal/
│   ├── astro/
│   │   ├── constants.go      Physical constants, ranges and helpers
│   │   ├── time.go           Mars24 solar time and leap-second table
│   │   ├── orbit.go          Kepler solver, vectors and geometry
│   │   ├── events.go         Opposition search
│   │   ├── observe.go        Combined observations and forecasts
│   │   └── astro_test.go     Numerical model regression tests
│   └── cli/
│       ├── cli.go            CLI configuration and dispatch
│       ├── report.go         Terminal reports, JSON and CSV
│       ├── diagram.go        ASCII orbital projection
│       ├── watch.go          Streaming clock, cancellation
│       └── cli_test.go       Command and output integration tests
├── Makefile
├── README.md
├── SCIENCE.md
├── CHANGELOG.md
└── LICENSE
```

## Validation

```bash
go test ./...
go test -cover ./...
go vet ./...
```

Or use `make check`. The tests include the NASA Mars24 worked examples,
leap-second boundaries, the Kepler equation, direct numerical parity with
the web edition, orbital bounds, opposition searches, strict input validation,
forecast exports, cancellation and output-error handling.

The published source release was built and tested with Go 1.27.5 on Linux
amd64. No third-party module download is required.

## Scientific scope

The results are educational geometric estimates — not a mission-grade
ephemeris, telescope-pointing system, observational data feed or spacecraft
navigation tool. See [SCIENCE.md](SCIENCE.md) for all model details and known
limitations.

License: GNU General Public License version 3 or later.
