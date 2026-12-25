// SPDX-License-Identifier: GPL-3.0-or-later
package cli

import (
	"fmt"
	"math"
	"strings"

	"areon-cli/internal/astro"
)

// orbitDiagram projects the sampled J2000 ellipses onto a fixed-width
// character grid. Horizontal and vertical scales compensate for the typical
// 2:1 terminal glyph aspect ratio. Markers are enlarged to a single character.
func orbitDiagram(g astro.Geometry) (string, error) {
	const width = 73
	const height = 29
	const extent = 1.80

	grid := make([][]rune, height)
	for y := range grid {
		grid[y] = make([]rune, width)
		for x := range grid[y] {
			grid[y][x] = ' '
		}
	}

	// Equal physical scale assuming cells are roughly twice as tall as wide.
	xScale := float64(height-3) / extent
	yScale := xScale / 2
	project := func(p astro.Vector) (int, int) {
		x := int(math.Round(float64(width/2) + p.X*xScale))
		y := int(math.Round(float64(height/2) - p.Y*yScale))
		return x, y
	}
	put := func(x, y int, mark rune, overwrite bool) {
		if x >= 0 && x < width && y >= 0 && y < height {
			if overwrite || grid[y][x] == ' ' {
				grid[y][x] = mark
			}
		}
	}

	// Draw both orbital paths before overlaying the current baseline.
	for _, body := range []struct {
		name astro.Body
		mark rune
	}{{astro.Mars, ':'}, {astro.Earth, '.'}} {
		path, err := astro.OrbitPath(body.name, g.EpochUTC, 720)
		if err != nil {
			return "", err
		}
		for _, point := range path {
			x, y := project(point)
			put(x, y, body.mark, false)
		}
	}

	earth, mars := g.Earth.Position, g.Mars.Position
	for step := 0; step <= 200; step++ {
		fraction := float64(step) / 200
		point := astro.Vector{X: earth.X + fraction*(mars.X-earth.X),
			Y: earth.Y + fraction*(mars.Y-earth.Y)}
		x, y := project(point)
		put(x, y, '-', false)
	}
	put(width/2, height/2, '*', true)
	ex, ey := project(earth)
	mx, my := project(mars)
	put(ex, ey, 'E', true)
	put(mx, my, 'M', true)

	var b strings.Builder
	fmt.Fprintln(&b, "J2000 ECLIPTIC PROJECTION (+X right, +Y up)")
	for _, row := range grid {
		fmt.Fprintln(&b, strings.TrimRight(string(row), " "))
	}
	fmt.Fprintln(&b, "* Sun | E Earth–Moon barycentre | M Mars")
	fmt.Fprintln(&b, ". Earth orbit | : Mars orbit | - projected Earth–Mars line")
	fmt.Fprintln(&b, "Equal AU scale for typical terminal cells; body sizes are symbolic.")
	return b.String(), nil
}
