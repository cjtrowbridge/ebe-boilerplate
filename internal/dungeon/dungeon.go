// Package dungeon holds the static terrain of one dungeon floor and the
// room-and-corridor generator that produces it. Terrain knows nothing about
// actors or items; it answers only "what is at this cell" and the two
// questions the rest of the game asks of terrain: can it be walked, and does
// it block sight.
package dungeon

import (
	"math/rand/v2"

	"ebe-boilerplate/internal/grid"
)

// Tile is the terrain kind of a single cell.
type Tile uint8

const (
	// TileWall is solid rock: it blocks both movement and sight.
	TileWall Tile = iota
	// TileFloor is open ground.
	TileFloor
	// TileStairsDown descends to the next floor. It is walkable.
	TileStairsDown
)

// Walkable reports whether an actor may occupy a cell of this terrain.
func (t Tile) Walkable() bool {
	return t == TileFloor || t == TileStairsDown
}

// Opaque reports whether this terrain blocks line of sight.
func (t Tile) Opaque() bool {
	return t == TileWall
}

// Level is one floor of the dungeon: a fixed-size grid of tiles plus the
// metadata the generator discovered while carving it.
type Level struct {
	W, H       int
	tiles      []Tile
	Rooms      []grid.Rect
	Entrance   grid.Point // where the player arrives on this floor
	StairsDown grid.Point
}

// NewLevel returns a w×h level filled entirely with solid rock.
func NewLevel(w, h int) *Level {
	return &Level{
		W:     w,
		H:     h,
		tiles: make([]Tile, w*h),
	}
}

// InBounds reports whether p addresses a cell of this level.
func (l *Level) InBounds(p grid.Point) bool {
	return p.X >= 0 && p.X < l.W && p.Y >= 0 && p.Y < l.H
}

// At returns the tile at p. Cells outside the level read as solid rock, so
// callers never need their own bounds check before asking.
func (l *Level) At(p grid.Point) Tile {
	if !l.InBounds(p) {
		return TileWall
	}
	return l.tiles[p.Y*l.W+p.X]
}

// Set writes the tile at p, ignoring out-of-bounds writes.
func (l *Level) Set(p grid.Point, t Tile) {
	if !l.InBounds(p) {
		return
	}
	l.tiles[p.Y*l.W+p.X] = t
}

// Walkable reports whether terrain permits standing at p. It says nothing
// about actors already there; see game.Blocker for that.
func (l *Level) Walkable(p grid.Point) bool {
	return l.At(p).Walkable()
}

// Opaque reports whether sight is blocked at p. Out-of-bounds cells are
// opaque, which caps field of view at the level border.
func (l *Level) Opaque(p grid.Point) bool {
	return l.At(p).Opaque()
}

// Config tunes the generator. The zero value is not useful; use
// DefaultConfig and adjust.
type Config struct {
	Width, Height int
	MaxRooms      int
	MinRoomSize   int
	MaxRoomSize   int
}

// DefaultConfig returns the generator settings used by the game: a wide,
// shallow floor of up to 20 rooms, which reliably fills an 80×40 map without
// feeling cramped.
func DefaultConfig() Config {
	return Config{
		Width:       80,
		Height:      40,
		MaxRooms:    20,
		MinRoomSize: 5,
		MaxRoomSize: 11,
	}
}

// Generate carves a floor of rooms joined by L-shaped corridors.
//
// Rooms are placed by rejection sampling: a candidate is accepted only if it
// keeps a one-cell rock buffer from every room already placed. Each accepted
// room is then tunnelled to its immediate predecessor, so the room graph is a
// path and the floor is connected by construction — every room is reachable
// from every other without any post-hoc connectivity repair.
//
// The player arrives at the centre of the first room and the stairs down sit
// at the centre of the last, which pushes the two as far apart in the
// placement order as the level allows.
func Generate(cfg Config, rng *rand.Rand) *Level {
	l := NewLevel(cfg.Width, cfg.Height)

	for range cfg.MaxRooms {
		w := cfg.MinRoomSize + rng.IntN(cfg.MaxRoomSize-cfg.MinRoomSize+1)
		h := cfg.MinRoomSize + rng.IntN(cfg.MaxRoomSize-cfg.MinRoomSize+1)
		// Keep a solid border: rooms never touch the outermost ring of cells.
		if w+2 > l.W || h+2 > l.H {
			continue
		}
		room := grid.Rect{
			X: 1 + rng.IntN(l.W-w-1),
			Y: 1 + rng.IntN(l.H-h-1),
			W: w,
			H: h,
		}

		if l.overlapsExisting(room) {
			continue
		}

		l.carveRoom(room)
		if len(l.Rooms) > 0 {
			l.carveCorridor(l.Rooms[len(l.Rooms)-1].Center(), room.Center(), rng)
		}
		l.Rooms = append(l.Rooms, room)
	}

	if len(l.Rooms) == 0 {
		// Degenerate configuration (a map too small for a single room). Carve a
		// one-cell chamber so the level is still playable rather than solid rock.
		fallback := grid.Rect{X: l.W / 2, Y: l.H / 2, W: 1, H: 1}
		l.carveRoom(fallback)
		l.Rooms = append(l.Rooms, fallback)
	}

	l.Entrance = l.Rooms[0].Center()
	l.StairsDown = l.Rooms[len(l.Rooms)-1].Center()
	l.Set(l.StairsDown, TileStairsDown)
	return l
}

// overlapsExisting reports whether room, grown by one cell on every side,
// touches any room already placed. The buffer is what keeps two rooms from
// sharing a wall and merging into one odd cavern.
func (l *Level) overlapsExisting(room grid.Rect) bool {
	padded := room.Expand(1)
	for _, other := range l.Rooms {
		if padded.Intersects(other) {
			return true
		}
	}
	return false
}

func (l *Level) carveRoom(room grid.Rect) {
	room.All(func(p grid.Point) {
		l.Set(p, TileFloor)
	})
}

// carveCorridor joins a and b with an L: one horizontal run and one vertical
// run, in an order chosen at random so the floor does not develop a visible
// bias toward one elbow shape.
func (l *Level) carveCorridor(a, b grid.Point, rng *rand.Rand) {
	if rng.IntN(2) == 0 {
		l.carveH(a.X, b.X, a.Y)
		l.carveV(a.Y, b.Y, b.X)
		return
	}
	l.carveV(a.Y, b.Y, a.X)
	l.carveH(a.X, b.X, b.Y)
}

func (l *Level) carveH(x1, x2, y int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		if l.At(grid.Pt(x, y)) == TileWall {
			l.Set(grid.Pt(x, y), TileFloor)
		}
	}
}

func (l *Level) carveV(y1, y2, x int) {
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		if l.At(grid.Pt(x, y)) == TileWall {
			l.Set(grid.Pt(x, y), TileFloor)
		}
	}
}

// RandomFloor returns a walkable cell chosen uniformly from the rooms of the
// level, skipping any cell rejected by exclude. It reports ok=false if no
// candidate survives after a bounded number of attempts, which lets callers
// give up on a crowded floor instead of looping forever.
func (l *Level) RandomFloor(rng *rand.Rand, exclude func(grid.Point) bool) (grid.Point, bool) {
	const attempts = 200
	for range attempts {
		room := l.Rooms[rng.IntN(len(l.Rooms))]
		p := grid.Pt(room.X+rng.IntN(room.W), room.Y+rng.IntN(room.H))
		if !l.Walkable(p) {
			continue
		}
		if exclude != nil && exclude(p) {
			continue
		}
		return p, true
	}
	return grid.Point{}, false
}
