// Package fov computes field of view by recursive shadowcasting.
//
// The algorithm sweeps the eight octants around the viewer. Within an octant
// it walks outward one row at a time, tracking the angular span still lit as a
// pair of slopes. An opaque cell narrows that span: the scan recurses into the
// still-visible wedge to its left and continues with the wedge to its right,
// so shadows fall behind obstacles without any per-cell ray tracing.
//
// The result is symmetric enough for play (if you can see a monster it can see
// you), walls bounding a lit room are themselves lit, and cost is proportional
// to the visible area rather than to radius squared.
package fov

import "ebe-boilerplate/internal/grid"

// octant holds the coordinate transform that maps the algorithm's canonical
// first octant onto one of the eight real octants.
type octant struct {
	xx, xy, yx, yy int
}

var octants = [8]octant{
	{1, 0, 0, 1},
	{0, 1, 1, 0},
	{0, -1, 1, 0},
	{-1, 0, 0, 1},
	{-1, 0, 0, -1},
	{0, -1, -1, 0},
	{0, 1, -1, 0},
	{1, 0, 0, -1},
}

// Compute marks every cell visible from origin within radius.
//
// opaque reports whether a cell blocks sight; it is called with coordinates
// that may lie outside the map, so it must handle out-of-bounds itself (a
// dungeon.Level does, treating rock beyond the border as opaque).
//
// visit is called once for each visible cell, including origin. A cell is
// never reported twice within a single call.
func Compute(origin grid.Point, radius int, opaque func(grid.Point) bool, visit func(grid.Point)) {
	if radius < 0 {
		return
	}
	visit(origin)
	if radius == 0 {
		return
	}

	s := &scan{
		origin:  origin,
		radius:  radius,
		radius2: radius * radius,
		opaque:  opaque,
		visit:   visit,
		seen:    make(map[grid.Point]struct{}),
	}
	s.seen[origin] = struct{}{}

	for _, o := range octants {
		s.cast(1, 1.0, 0.0, o)
	}
}

type scan struct {
	origin  grid.Point
	radius  int
	radius2 int
	opaque  func(grid.Point) bool
	visit   func(grid.Point)
	seen    map[grid.Point]struct{}
}

// cast walks rows outward through one octant between the slopes start (the
// left, steeper edge) and end (the right edge), reporting what it can see.
func (s *scan) cast(row int, start, end float64, o octant) {
	if start < end {
		return
	}

	blocked := false
	newStart := 0.0

	for j := row; j <= s.radius && !blocked; j++ {
		dy := -j
		for dx := -j - 1; dx <= 0; {
			dx++

			// Slopes of this cell's left and right edges, as seen from the origin.
			lSlope := (float64(dx) - 0.5) / (float64(dy) + 0.5)
			rSlope := (float64(dx) + 0.5) / (float64(dy) - 0.5)

			if start < rSlope {
				// Entirely right of the lit wedge; keep walking this row.
				continue
			}
			if end > lSlope {
				// Entirely left of it; the rest of the row is out of the wedge.
				break
			}

			p := grid.Pt(
				s.origin.X+dx*o.xx+dy*o.xy,
				s.origin.Y+dx*o.yx+dy*o.yy,
			)

			if dx*dx+dy*dy <= s.radius2 {
				if _, dup := s.seen[p]; !dup {
					s.seen[p] = struct{}{}
					s.visit(p)
				}
			}

			isOpaque := s.opaque(p)
			if blocked {
				if isOpaque {
					// Still inside the same run of wall; push the lit edge right.
					newStart = rSlope
					continue
				}
				// The wall run ended: resume scanning from where it stopped.
				blocked = false
				start = newStart
				continue
			}

			if isOpaque && j < s.radius {
				// A new obstruction. Recurse into the wedge still visible to its
				// left, then continue this row with the wedge to its right.
				blocked = true
				s.cast(j+1, start, lSlope, o)
				newStart = rSlope
			}
		}
	}
}
