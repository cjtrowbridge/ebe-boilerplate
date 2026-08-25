// Package grid provides the integer-lattice primitives shared by every other
// package: points, rectangles, the eight compass directions, and a Bresenham
// line. It deliberately depends on nothing outside the standard library so the
// geometry can be tested in isolation.
package grid

// Point is a cell coordinate on the dungeon lattice. The origin is the
// top-left cell; X grows right and Y grows down, matching screen order.
type Point struct {
	X, Y int
}

// Pt is shorthand for Point{X, Y}.
func Pt(x, y int) Point {
	return Point{X: x, Y: y}
}

// Add returns p translated by q.
func (p Point) Add(q Point) Point {
	return Point{X: p.X + q.X, Y: p.Y + q.Y}
}

// Sub returns the vector from q to p.
func (p Point) Sub(q Point) Point {
	return Point{X: p.X - q.X, Y: p.Y - q.Y}
}

// Chebyshev returns the king-move distance between p and q: the number of
// steps needed when diagonals cost the same as orthogonals. This is the
// distance that decides melee adjacency.
func (p Point) Chebyshev(q Point) int {
	return max(abs(p.X-q.X), abs(p.Y-q.Y))
}

// Manhattan returns the four-way step distance between p and q.
func (p Point) Manhattan(q Point) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y)
}

// Adjacent reports whether q is one king-move away from p. A point is not
// adjacent to itself.
func (p Point) Adjacent(q Point) bool {
	d := p.Chebyshev(q)
	return d == 1
}

// Rect is an axis-aligned rectangle of cells with its top-left corner at
// (X, Y). Width and height are cell counts, so the rectangle covers
// X..X+W-1 horizontally and Y..Y+H-1 vertically.
type Rect struct {
	X, Y, W, H int
}

// Center returns the middle cell of r, biased toward the top-left on even
// dimensions.
func (r Rect) Center() Point {
	return Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// Contains reports whether p lies inside r.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// Intersects reports whether r and o share at least one cell.
func (r Rect) Intersects(o Rect) bool {
	return r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H
}

// Expand returns r grown by n cells on every side. Negative n shrinks it.
// Used to keep a one-cell rock buffer between rooms.
func (r Rect) Expand(n int) Rect {
	return Rect{X: r.X - n, Y: r.Y - n, W: r.W + 2*n, H: r.H + 2*n}
}

// All calls fn for every cell in r, in row-major order.
func (r Rect) All(fn func(p Point)) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			fn(Point{X: x, Y: y})
		}
	}
}

// Directions holds the eight king-move steps, ordered clockwise from north.
var Directions = [8]Point{
	{X: 0, Y: -1},  // N
	{X: 1, Y: -1},  // NE
	{X: 1, Y: 0},   // E
	{X: 1, Y: 1},   // SE
	{X: 0, Y: 1},   // S
	{X: -1, Y: 1},  // SW
	{X: -1, Y: 0},  // W
	{X: -1, Y: -1}, // NW
}

// Sign returns the unit step from p toward q along each axis independently,
// which is the greedy direction a chasing monster wants to take.
func (p Point) Sign(q Point) Point {
	return Point{X: sign(q.X - p.X), Y: sign(q.Y - p.Y)}
}

// Line returns the Bresenham cells from a to b inclusive of both ends.
// Monsters use it to walk toward the player and the renderer could use it for
// targeting; it is exact and symmetric enough for both.
func Line(a, b Point) []Point {
	dx, dy := abs(b.X-a.X), abs(b.Y-a.Y)
	sx, sy := sign(b.X-a.X), sign(b.Y-a.Y)
	err := dx - dy

	pts := make([]Point, 0, max(dx, dy)+1)
	cur := a
	for {
		pts = append(pts, cur)
		if cur == b {
			return pts
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			cur.X += sx
		}
		if e2 < dx {
			err += dx
			cur.Y += sy
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}
