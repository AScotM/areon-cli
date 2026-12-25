# Areon-CLI scientific model

## Chronometry

The native Go implementation follows the published NASA GISS **Mars24
Sunclock algorithm**, based on Allison (1997) and Allison & McEwen (2000).

1. Convert UTC to a Julian date.
2. Apply the historically effective TAI–UTC offset and the 32.184-second
   TAI-to-Terrestrial-Time offset.
3. Compute mean anomaly, fictitious mean Sun and periodic perturbations.
4. Calculate the equation of centre and areocentric solar longitude Ls.
5. Calculate Mars Sol Date and its fractional sol, giving mean solar time
   at Airy-0 (MTC), with a mean sol length of 1.0274912517 Earth days.
6. Apply the east-positive longitude correction for local mean solar time,
   then the equation of time for local true solar time.

The clock and season model use degrees for angular input and convert to
radians before trigonometric operations. The equation of time in the result
is expressed in Martian hours; its human-readable display uses Martian minutes.

The leap-second table covers 1972-01-01 through the effective offset on
2017-01-01. No subsequent leap seconds are assumed. Update the table when
new historical leap-second data become available. Standard Go time values
cannot represent a leap second as 23:59:60.

Northern hemispheric seasons correspond to Ls sectors of 90 degrees:
spring (0–90), summer (90–180), autumn (180–270) and winter (270–360).
Southern seasons are reversed. Angular progress within a sector does not
represent the fraction of season duration, because Mars's orbit is eccentric.

Reference: NASA GISS,
[Mars24 algorithm and worked examples](https://www.giss.nasa.gov/tools/mars24/help/algorithm.html).

## Orbital model

Areon-CLI uses JPL Solar System Dynamics' approximate Keplerian elements and
rates, Table 1, expressed in the J2000 mean ecliptic and equinox.
The table is valid for 1800–2050; the application starts in 1972 because of
its time conversion model.

The Earth row is the Earth–Moon barycentre, not the exact position of Earth's
centre. Elliptical elements are evaluated at the TT epoch, treating TT as
an approximation to TDB. The eccentric anomaly is obtained with
Newton–Raphson iteration of Kepler's equation, E - e sin(E) = M.
Two orbital-plane coordinates are rotated into the three-dimensional
heliocentric ecliptic reference frame.

All vector lengths are in astronomical units (AU). One AU is
149,597,870.7 km. The average spherical Mars radius in the disk-size model
is 3,389.5 km.

- Distance: norm of the Mars vector minus the Earth vector.
- Phase angle: angle at Mars between the Earth and Sun directions.
- Illumination: 50 × (1 + cos(phase angle)) percent.
- Elongation: angle at Earth between Mars and the Sun.
- Disk diameter: 2 × asin(radius / distance), converted to arcseconds.
- One-way light time: distance / 299,792.458 km/s, converted to minutes.
- Distance change: estimated separation at epoch + 24 Earth hours minus
  separation at the requested epoch.

The ASCII diagram samples both ellipses at the epoch, projects onto J2000
XY, and uses an approximate 2:1 character-cell aspect ratio. Planet symbols
are deliberately magnified to one character. The printed vector measurements
are three-dimensional, while the diagram is only a projection.

Reference: JPL SSD,
[Approximate positions of the planets](https://ssd.jpl.nasa.gov/planets/approx_pos.html).

## Opposition search

At a geometric opposition, the geocentric ecliptic longitude of Mars equals
the anti-solar longitude. The search evaluates the signed difference
wrapped to [-180°, 180°) at 24-hour intervals, rejects false sign changes
across the conjunction discontinuity, and bisects a valid crossing until
the remaining interval is under one second.

This is numerical convergence, not an observational accuracy claim. The
reported UTC timestamp is rounded to a minute; actual opposition timing may
differ because the model omits observational corrections. The distance,
elongation and illumination at opposition use the unrounded search result.
Opposition is not necessarily the date of closest Earth–Mars approach.

The application accepts observation epochs through the end of 2047, leaving
model coverage through 2050 for forecasts and opposition searches.

## Modeling limitations

This model does not compute apparent light-time-corrected coordinates,
topocentric observer positions, parallax, aberration, gravitational deflection,
atmospheric refraction or a high-precision planetary integration.

It is intended for educational use, offline scientific exploration,
approximate ephemeris analysis and model comparison. It is not suitable
for mission planning, telescope pointing or precise astronomical observations.

Reference for the planetary context:
[NASA Mars facts](https://science.nasa.gov/mars/facts/).

All source equations are implemented locally. The program does not connect
to NASA, JPL or other remote systems and does not claim their endorsement.
