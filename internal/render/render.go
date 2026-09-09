// Package render draws a game.State's current level into a scrolling
// viewport, applying fog-of-war: unexplored cells are blank, explored-but-
// not-currently-visible cells are dimmed, and visible cells are drawn at
// full brightness. Actors and items are only drawn while visible.
package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"ebe-boilerplate/internal/biome"
	"ebe-boilerplate/internal/dungeon"
	"ebe-boilerplate/internal/game"
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/item"
	"ebe-boilerplate/internal/sprite"
)

// colLookCursor outlines the examined cell while game.ModeLook is active.
var colLookCursor = color.RGBA{R: 0xE8, G: 0x62, B: 0x2B, A: 0xFF}

// exploredAlpha dims a remembered-but-not-visible tile to this fraction of
// full brightness.
const exploredAlpha = 0.35

// Camera is the viewport into the level, in tile coordinates.
type Camera struct {
	OriginX, OriginY int
	ViewW, ViewH     int
}

// CenterOn moves the camera to center p, clamped so the viewport never
// scrolls past the level's edges.
func (c *Camera) CenterOn(p grid.Point, levelW, levelH int) {
	c.OriginX = p.X - c.ViewW/2
	c.OriginY = p.Y - c.ViewH/2

	c.OriginX = clamp(c.OriginX, 0, max(0, levelW-c.ViewW))
	c.OriginY = clamp(c.OriginY, 0, max(0, levelH-c.ViewH))
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Draw paints the map viewport of st's current level onto screen at the
// given tile size, using cam's current position.
func Draw(screen *ebiten.Image, st *game.State, set sprite.Set, cam Camera, tileSize int) {
	l := st.Level
	for vy := range cam.ViewH {
		for vx := range cam.ViewW {
			p := grid.Point{X: cam.OriginX + vx, Y: cam.OriginY + vy}
			if !l.Terrain.InBounds(p) {
				continue
			}
			idx := p.Y*l.Terrain.W + p.X
			if !l.Explored[idx] {
				continue
			}

			id := tileSprite(l.Terrain.At(p), l.Biome, p)
			img := set[id]
			if img == nil {
				continue
			}

			alpha := float32(1)
			if !l.Visible[idx] {
				alpha = exploredAlpha
			}
			drawTile(screen, img, vx, vy, tileSize, alpha)
		}
	}

	for _, it := range l.Items {
		vx, vy, ok := toView(it.Pos, cam)
		if !ok || !visibleAt(l, it.Pos) {
			continue
		}
		if img := set[item.Defs[it.ID].Sprite]; img != nil {
			drawTile(screen, img, vx, vy, tileSize, 1)
		}
	}

	for _, a := range l.Actors {
		if a.Dead {
			continue
		}
		vx, vy, ok := toView(a.Pos, cam)
		if !ok {
			continue
		}
		if !a.IsPlayer && !visibleAt(l, a.Pos) {
			continue
		}
		if img := set[a.Sprite]; img != nil {
			drawTile(screen, img, vx, vy, tileSize, 1)
		}
	}

	if st.Mode == game.ModeLook {
		if vx, vy, ok := toView(st.LookCursor, cam); ok {
			f := float32(tileSize)
			vector.StrokeRect(screen, float32(vx*tileSize), float32(vy*tileSize), f, f, 2, colLookCursor, false)
		}
	}
}

func visibleAt(l *game.Level, p grid.Point) bool {
	return l.Visible[p.Y*l.Terrain.W+p.X]
}

func toView(p grid.Point, cam Camera) (vx, vy int, ok bool) {
	vx, vy = p.X-cam.OriginX, p.Y-cam.OriginY
	if vx < 0 || vy < 0 || vx >= cam.ViewW || vy >= cam.ViewH {
		return 0, 0, false
	}
	return vx, vy, true
}

func drawTile(screen, img *ebiten.Image, vx, vy, tileSize int, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(vx*tileSize), float64(vy*tileSize))
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(alpha)
	}
	screen.DrawImage(img, op)
}

// tileSprite maps terrain at p onto one of its biome's art variants,
// choosing among Floor/Wall variants deterministically by cell so a floor
// reads as textured rather than uniformly tiled.
func tileSprite(t dungeon.Tile, b biome.Def, p grid.Point) sprite.ID {
	switch t {
	case dungeon.TileWall:
		return pickVariant(b.Tiles.Wall, p)
	case dungeon.TileStairsDown:
		return b.Tiles.Stairs
	default:
		return pickVariant(b.Tiles.Floor, p)
	}
}

func pickVariant(variants []sprite.ID, p grid.Point) sprite.ID {
	if len(variants) == 0 {
		return sprite.None
	}
	return variants[(p.X+p.Y*7)%len(variants)]
}
