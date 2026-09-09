// Package sprite generates the game's tile and entity art procedurally, at
// startup, using flat-color shape primitives instead of loaded image files.
// Every caller addresses art by a stable ID rather than a path, so a future
// PNG-backed loader can populate the same Set type without any renderer or
// game-logic change.
package sprite

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ID names one piece of art: a terrain tile variant, an actor, or an item.
type ID int

const (
	None ID = iota
	FloorA
	FloorB
	Wall
	Stairs
	Player
	Wretch
	HollowFace
	Drifter
	ItemRag
	ItemBottle
	ItemFlare
	ItemPipe
	ItemBolts
)

// Set maps every ID to its generated tile image.
type Set map[ID]*ebiten.Image

// Palette holds the fixed colors shared across the Yellow Rooms biome art so
// tiles and actors read as one consistent, slightly nauseating place.
var (
	colFloorBase  = color.RGBA{R: 0xE8, G: 0xD9, B: 0x7A, A: 0xFF}
	colFloorAlt   = color.RGBA{R: 0xDC, G: 0xC9, B: 0x6A, A: 0xFF}
	colStain      = color.RGBA{R: 0x8C, G: 0x7A, B: 0x2E, A: 0xFF}
	colWallFill   = color.RGBA{R: 0xC9, G: 0xB4, B: 0x58, A: 0xFF}
	colWellDark   = color.RGBA{R: 0x4A, G: 0x3F, B: 0x1D, A: 0xFF}
	colSkin       = color.RGBA{R: 0xF0, G: 0xD9, B: 0xA8, A: 0xFF}
	colPlayerBody = color.RGBA{R: 0x4F, G: 0xA8, B: 0xE8, A: 0xFF}
	colWretchBody = color.RGBA{R: 0x6B, G: 0x7A, B: 0x5E, A: 0xFF}
	colWretchEye  = color.RGBA{R: 0xC4, G: 0x3D, B: 0x3D, A: 0xFF}
	colHollowBody = color.RGBA{R: 0xEF, G: 0xE9, B: 0xDA, A: 0xFF}
	colHollowFace = color.RGBA{R: 0x1A, G: 0x1A, B: 0x1A, A: 0xFF}
	colDrifter    = color.RGBA{R: 0x8A, G: 0x8A, B: 0x8A, A: 0xFF}
	colRag        = color.RGBA{R: 0x9C, G: 0x8E, B: 0x6B, A: 0xFF}
	colBottle     = color.RGBA{R: 0x4C, G: 0x7A, B: 0x5E, A: 0xFF}
	colFlare      = color.RGBA{R: 0xE8, G: 0x62, B: 0x2B, A: 0xFF}
	colPipe       = color.RGBA{R: 0x8A, G: 0x8A, B: 0x8A, A: 0xFF}
	colBolt       = color.RGBA{R: 0xC9, G: 0xB4, B: 0x58, A: 0xFF}
)

// Generate builds one size x size image per ID and returns them as a Set.
func Generate(size int) Set {
	s := Set{}
	f := float32(size)

	floorA := ebiten.NewImage(size, size)
	vector.FillRect(floorA, 0, 0, f, f, colFloorBase, false)
	vector.FillRect(floorA, f*0.15, f*0.15, 2, 2, colStain, false)
	vector.FillRect(floorA, f*0.3, f*0.2, 1, 1, colStain, false)
	s[FloorA] = floorA

	floorB := ebiten.NewImage(size, size)
	vector.FillRect(floorB, 0, 0, f, f, colFloorAlt, false)
	vector.FillRect(floorB, f*0.65, f*0.7, 2, 2, colStain, false)
	vector.FillRect(floorB, f*0.75, f*0.55, 1, 1, colStain, false)
	s[FloorB] = floorB

	wall := ebiten.NewImage(size, size)
	vector.FillRect(wall, 0, 0, f, f, colWallFill, false)
	vector.StrokeRect(wall, 1, 1, f-2, f-2, 1, colStain, false)
	s[Wall] = wall

	stairs := ebiten.NewImage(size, size)
	vector.FillRect(stairs, 0, 0, f, f, colFloorBase, false)
	vector.FillRect(stairs, f*0.2, f*0.2, f*0.6, f*0.6, colWellDark, false)
	vector.StrokeRect(stairs, f*0.2, f*0.2, f*0.6, f*0.6, 1, colStain, false)
	s[Stairs] = stairs

	s[Player] = silhouette(size, colPlayerBody, colSkin)
	s[Drifter] = silhouette(size, colDrifter, colSkin)

	wretch := ebiten.NewImage(size, size)
	vector.FillRect(wretch, f*0.2, f*0.45, f*0.6, f*0.4, colWretchBody, false)
	vector.FillRect(wretch, f*0.3, f*0.3, f*0.4, f*0.3, colWretchBody, false)
	vector.FillCircle(wretch, f*0.4, f*0.42, 1, colWretchEye, false)
	vector.FillCircle(wretch, f*0.6, f*0.42, 1, colWretchEye, false)
	s[Wretch] = wretch

	hollow := ebiten.NewImage(size, size)
	vector.FillRect(hollow, f*0.4, f*0.15, f*0.2, f*0.8, colHollowBody, false)
	vector.FillCircle(hollow, f*0.5, f*0.3, f*0.15, colHollowFace, false)
	s[HollowFace] = hollow

	rag := ebiten.NewImage(size, size)
	vector.FillRect(rag, f*0.3, f*0.35, f*0.4, f*0.3, colRag, false)
	s[ItemRag] = rag

	bottle := ebiten.NewImage(size, size)
	vector.FillRect(bottle, f*0.35, f*0.25, f*0.3, f*0.5, colBottle, false)
	vector.StrokeRect(bottle, f*0.35, f*0.25, f*0.3, f*0.5, 1, colWellDark, false)
	s[ItemBottle] = bottle

	flare := ebiten.NewImage(size, size)
	vector.FillRect(flare, f*0.15, f*0.47, f*0.7, f*0.06, colFlare, false)
	vector.FillRect(flare, f*0.47, f*0.15, f*0.06, f*0.7, colFlare, false)
	s[ItemFlare] = flare

	pipe := ebiten.NewImage(size, size)
	vector.StrokeLine(pipe, f*0.18, f*0.82, f*0.82, f*0.18, f*0.14, colPipe, true)
	s[ItemPipe] = pipe

	bolts := ebiten.NewImage(size, size)
	for i := range 3 {
		off := float32(i) * f * 0.18
		vector.FillRect(bolts, f*0.2+off, f*0.3, f*0.08, f*0.4, colBolt, false)
	}
	s[ItemBolts] = bolts

	return s
}

// silhouette draws the shared humanoid shape (round head, rectangular body)
// used for the player and any non-hostile human NPC, in the given body color.
func silhouette(size int, body, skin color.Color) *ebiten.Image {
	f := float32(size)
	img := ebiten.NewImage(size, size)
	vector.FillRect(img, f*0.3, f*0.45, f*0.4, f*0.45, body, false)
	vector.FillCircle(img, f*0.5, f*0.3, f*0.18, skin, false)
	return img
}
