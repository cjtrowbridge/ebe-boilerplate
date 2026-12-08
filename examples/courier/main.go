// Standalone optional example. Copy this directory over cmd/app in a sample fork.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

//go:embed sheet.png
var sheetData []byte

//go:embed manifest.json
var manifest []byte

type spec struct {
	Cell, Frames, FPS int
	Entities          []struct{ Name string }
}
type game struct {
	spec
	sheet    *ebiten.Image
	id, tick int
	paused   bool
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 {
		g.id = (g.id + 1) % len(g.Entities)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.paused = !g.paused
	}
	if !g.paused {
		g.tick = (g.tick + 1) % (60 * g.Frames / g.FPS)
	}
	return nil
}
func (g *game) Layout(w, h int) (int, int) { return max(1, w), max(1, h) }
func (g *game) Draw(dst *ebiten.Image) {
	dst.Fill(color.RGBA{48, 42, 53, 255})
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	frame := g.tick * g.FPS / 60
	x, y := frame*g.Cell, g.id*g.Cell
	sprite := g.sheet.SubImage(image.Rect(x, y, x+g.Cell, y+g.Cell)).(*ebiten.Image)
	scale := max(1, min(w, h-24)/g.Cell)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(scale), float64(scale))
	op.GeoM.Translate(float64(w-scale*g.Cell)/2, float64(h-scale*g.Cell)/2)
	dst.DrawImage(sprite, &op)
	ebitenutil.DebugPrint(dst, fmt.Sprintf("%s   Right/tap: next   Space: pause", g.Entities[g.id]))
}
func main() {
	g := &game{}
	if err := json.Unmarshal(manifest, &g.spec); err != nil {
		log.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(sheetData))
	if err != nil {
		log.Fatal(err)
	}
	g.sheet = ebiten.NewImageFromImage(img)
	ebiten.SetWindowSize(480, 360)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
