// SPDX-License-Identifier: GPL-3.0-or-later
package astro

import (
	"fmt"
	"math"
	"time"
)

// Body identifies a heliocentric orbital model. Earth is represented by the
// Earth–Moon barycentre, as in JPL's approximate orbital element table.
type Body string

const (
	Earth Body = "earth_moon_barycenter"
	Mars  Body = "mars"
)

// Elements are J2000 ecliptic Keplerian elements. Rates in the source table
// are per Julian century. a is in astronomical units; angles are degrees.
type Elements struct {
	SemiMajorAxis       float64 `json:"semi_major_axis_au"`
	Eccentricity        float64 `json:"eccentricity"`
	Inclination         float64 `json:"inclination_deg"`
	MeanLongitude       float64 `json:"mean_longitude_deg"`
	PerihelionLongitude float64 `json:"perihelion_longitude_deg"`
	AscendingNode       float64 `json:"ascending_node_deg"`
}

type elementSeries struct {
	base, rate [6]float64
}

// JPL SSD Table 1, 1800–2050. The sequence is a, e, i, L, longitude of
// perihelion, and ascending-node longitude. Earth uses the EM Bary row.
var orbitalSeries = map[Body]elementSeries{
	Earth: {
		base: [6]float64{1.00000261, 0.01671123, -0.00001531, 100.46457166, 102.93768193, 0},
		rate: [6]float64{0.00000562, -0.00004392, -0.01294668, 35999.37244981, 0.32327364, 0},
	},
	Mars: {
		base: [6]float64{1.52371034, 0.09339410, 1.84969142, -4.55343205, -23.94362959, 49.55953891},
		rate: [6]float64{0.00001847, 0.00007882, -0.00813131, 19140.30268499, 0.44441088, -0.29257343},
	},
}

// Vector is a position in the J2000 mean ecliptic Cartesian frame, in AU.
type Vector struct {
	X float64 `json:"x_au"`
	Y float64 `json:"y_au"`
	Z float64 `json:"z_au"`
}

func (v Vector) Subtract(other Vector) Vector {
	return Vector{v.X - other.X, v.Y - other.Y, v.Z - other.Z}
}

func (v Vector) Norm() float64 {
	return math.Hypot(math.Hypot(v.X, v.Y), v.Z)
}

func (v Vector) Dot(other Vector) float64 {
	return v.X*other.X + v.Y*other.Y + v.Z*other.Z
}

func angleBetween(a, b Vector) float64 {
	return degrees(math.Acos(clamp(a.Dot(b)/(a.Norm()*b.Norm()), -1, 1)))
}

// OrbitalElements computes the time-varying approximation at epoch.
func OrbitalElements(body Body, epoch time.Time) (Elements, error) {
	series, found := orbitalSeries[body]
	if !found {
		return Elements{}, fmt.Errorf("unknown body %q", body)
	}
	jd, err := JulianTT(epoch)
	if err != nil {
		return Elements{}, err
	}

	centuries := (jd - 2451545.0) / 36525.0
	var values [6]float64
	for index := range values {
		values[index] = series.base[index] + series.rate[index]*centuries
	}

	return Elements{
		SemiMajorAxis: values[0], Eccentricity: values[1],
		Inclination: values[2], MeanLongitude: wrap(values[3], 360),
		PerihelionLongitude: wrap(values[4], 360), AscendingNode: wrap(values[5], 360),
	}, nil
}

// SolveKepler solves E - e*sin(E) = M by Newton–Raphson iteration.
// M and E are in radians; only elliptical orbits with 0 <= e < 1 are valid.
func SolveKepler(mean, eccentricity float64) (float64, error) {
	if math.IsNaN(mean) || math.IsInf(mean, 0) ||
		math.IsNaN(eccentricity) || eccentricity < 0 || eccentricity >= 1 {
		return 0, fmt.Errorf("invalid elliptical Kepler inputs")
	}

	// Normalize the anomaly while preserving full revolutions in the result.
	normalized := wrap(mean+math.Pi, 2*math.Pi) - math.Pi
	revolutions := mean - normalized
	eccentricAnomaly := normalized + eccentricity*math.Sin(normalized)
	if eccentricity > 0.8 && math.Abs(normalized) > 1e-14 {
		eccentricAnomaly = math.Copysign(math.Pi, normalized)
	}

	for iteration := 0; iteration < 50; iteration++ {
		residual := eccentricAnomaly - eccentricity*math.Sin(eccentricAnomaly) - normalized
		derivative := 1 - eccentricity*math.Cos(eccentricAnomaly)
		delta := residual / derivative
		eccentricAnomaly -= delta
		if math.Abs(delta) < 1e-12 {
			return eccentricAnomaly + revolutions, nil
		}
	}
	return 0, fmt.Errorf("Kepler solver failed to converge")
}

// orbitalPoint rotates coordinates from the orbital plane into J2000 space.
func orbitalPoint(el Elements, eccentricAnomaly float64) Vector {
	x := el.SemiMajorAxis * (math.Cos(eccentricAnomaly) - el.Eccentricity)
	y := el.SemiMajorAxis * math.Sqrt(1-el.Eccentricity*el.Eccentricity) * math.Sin(eccentricAnomaly)

	argument := el.PerihelionLongitude - el.AscendingNode
	u := cosDegrees(argument)*x - sinDegrees(argument)*y
	v := sinDegrees(argument)*x + cosDegrees(argument)*y

	return Vector{
		X: cosDegrees(el.AscendingNode)*u - sinDegrees(el.AscendingNode)*cosDegrees(el.Inclination)*v,
		Y: sinDegrees(el.AscendingNode)*u + cosDegrees(el.AscendingNode)*cosDegrees(el.Inclination)*v,
		Z: sinDegrees(el.Inclination) * v,
	}
}

// PlanetState contains the instantaneous geometric orbital solution.
type PlanetState struct {
	Body             Body     `json:"body"`
	Elements         Elements `json:"elements"`
	Position         Vector   `json:"position_j2000"`
	DistanceFromSun  float64  `json:"distance_from_sun_au"`
	MeanAnomaly      float64  `json:"mean_anomaly_deg"`
	EccentricAnomaly float64  `json:"eccentric_anomaly_deg"`
}

func Position(body Body, epoch time.Time) (PlanetState, error) {
	el, err := OrbitalElements(body, epoch)
	if err != nil {
		return PlanetState{}, err
	}

	mean := signedDegrees(el.MeanLongitude - el.PerihelionLongitude)
	eccentric, err := SolveKepler(radians(mean), el.Eccentricity)
	if err != nil {
		return PlanetState{}, err
	}

	position := orbitalPoint(el, eccentric)
	return PlanetState{
		Body: body, Elements: el, Position: position,
		DistanceFromSun: position.Norm(),
		MeanAnomaly:     wrap(mean, 360), EccentricAnomaly: wrap(degrees(eccentric), 360),
	}, nil
}

// Geometry is an instantaneous geometric calculation, not an apparent
// light-time-corrected ephemeris.
type Geometry struct {
	EpochUTC            time.Time   `json:"epoch_utc"`
	Earth               PlanetState `json:"earth"`
	Mars                PlanetState `json:"mars"`
	DistanceAU          float64     `json:"earth_mars_distance_au"`
	DistanceKM          float64     `json:"earth_mars_distance_km"`
	IlluminationPercent float64     `json:"illumination_percent"`
	PhaseAngle          float64     `json:"phase_angle_deg"`
	SolarElongation     float64     `json:"solar_elongation_deg"`
	DiameterArcseconds  float64     `json:"diameter_arcsec"`
	LightMinutes        float64     `json:"light_time_minutes"`
}

// GeometryAt calculates Earth–Mars separation, phase, diameter and light time.
func GeometryAt(epoch time.Time) (Geometry, error) {
	earth, err := Position(Earth, epoch)
	if err != nil {
		return Geometry{}, err
	}
	mars, err := Position(Mars, epoch)
	if err != nil {
		return Geometry{}, err
	}

	sun := Vector{}
	earthToMars := mars.Position.Subtract(earth.Position)
	separationAU := earthToMars.Norm()
	separationKM := separationAU * AUKM
	phase := angleBetween(sun.Subtract(mars.Position), earth.Position.Subtract(mars.Position))
	elongation := angleBetween(sun.Subtract(earth.Position), earthToMars)

	return Geometry{
		EpochUTC: epoch.UTC(), Earth: earth, Mars: mars,
		DistanceAU: separationAU, DistanceKM: separationKM,
		IlluminationPercent: 50 * (1 + cosDegrees(phase)),
		PhaseAngle:          phase, SolarElongation: elongation,
		DiameterArcseconds: 2 * degrees(math.Asin(RadiusKM/separationKM)) * 3600,
		LightMinutes:       separationKM / LightKMS / 60,
	}, nil
}

// OrbitPath samples a fixed-epoch ellipse for a schematic orbital diagram.
// The positions include inclination; projection is the caller's choice.
func OrbitPath(body Body, epoch time.Time, samples int) ([]Vector, error) {
	if samples < 2 || samples > 10000 {
		return nil, fmt.Errorf("orbit path sample count must be between 2 and 10000")
	}
	elements, err := OrbitalElements(body, epoch)
	if err != nil {
		return nil, err
	}
	path := make([]Vector, 0, samples+1)
	for index := 0; index <= samples; index++ {
		anomaly := 2 * math.Pi * float64(index) / float64(samples)
		path = append(path, orbitalPoint(elements, anomaly))
	}
	return path, nil
}
