// Package main is a self-contained Ebitengine starter demo. Delete or replace
// this file when creating an application of your own.
package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
)

// ScreenWidth and ScreenHeight define the initial window size in logical pixels.
const (
	ScreenWidth  = 640
	ScreenHeight = 480
	FrameRate    = 60
	Label        = "Hello, world."

	BounceLoss = 0.82
	Friction   = 0.995
	StopSpeed  = 1.0
)

var face = basicfont.Face7x13
var labelWidth = font.MeasureString(face, Label).Ceil()
var labelHeight = face.Metrics().Height.Ceil()

// Game implements a draggable text label with simple inertial motion.
type Game struct {
	width, height int
	touch         ebiten.TouchID
	touchDrag     bool
	x, y          float64
	vx, vy        float64
	dragging      bool
	dragOffsetX   float64
	dragOffsetY   float64
	lastPointerX  float64
	lastPointerY  float64
}

// NewGame returns a new Game instance.
func NewGame() *Game {
	return &Game{
		width: ScreenWidth, height: ScreenHeight,
		x:  float64(ScreenWidth-labelWidth) / 2,
		y:  float64(ScreenHeight-labelHeight) / 2,
		vx: 2.8,
		vy: 1.9,
	}
}

// Update runs once per game tick.
func (g *Game) Update() error {
	if !ebiten.IsFocused() {
		g.dragging = false
		g.touchDrag = false
		g.vx, g.vy = 0, 0
		return nil
	}
	x, y := ebiten.CursorPosition()
	pressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	held := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if !g.dragging {
		for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
			tx, ty := ebiten.TouchPosition(id)
			if g.contains(float64(tx), float64(ty)) {
				g.touch, g.touchDrag = id, true
				pressed = true
				break
			}
		}
	}
	if g.touchDrag {
		held = inpututil.TouchPressDuration(g.touch) > 0
		x, y = ebiten.TouchPosition(g.touch)
	}
	mx, my := float64(x), float64(y)
	if pressed && !g.dragging && g.contains(mx, my) {
		g.lastPointerX, g.lastPointerY = mx, my
		g.dragging = true
		g.dragOffsetX = mx - g.x
		g.dragOffsetY = my - g.y
		g.vx, g.vy = 0, 0
	}

	if g.dragging {
		if held {
			g.vx = mx - g.lastPointerX
			g.vy = my - g.lastPointerY
			g.x = mx - g.dragOffsetX
			g.y = my - g.dragOffsetY
		} else {
			g.dragging = false
			g.touchDrag = false
		}
	} else {
		if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
			g.vx, g.vy = -3, 0
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
			g.vx, g.vy = 3, 0
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
			g.vx, g.vy = 0, -3
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
			g.vx, g.vy = 0, 3
		}
		g.x += g.vx
		g.y += g.vy
		g.vx *= Friction
		g.vy *= Friction
		if math.Hypot(g.vx, g.vy) < StopSpeed {
			g.vx, g.vy = 0, 0
		}
	}

	g.bounce()
	g.lastPointerX, g.lastPointerY = mx, my
	return nil
}

// Draw renders the current frame.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 30, G: 30, B: 46, A: 255})
	text.Draw(screen, Label, face, int(g.x), int(g.y)+face.Metrics().Ascent.Ceil(), color.White)
}

// Layout returns the screen size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.width, g.height = max(1, outsideWidth), max(1, outsideHeight)
	return g.width, g.height
}

func (g *Game) contains(x, y float64) bool {
	return x >= g.x && x <= g.x+float64(labelWidth) && y >= g.y && y <= g.y+float64(labelHeight)
}

func (g *Game) bounce() {
	if g.x < 0 {
		g.x = 0
		g.vx = math.Abs(g.vx) * BounceLoss
	} else if g.x > float64(max(0, g.width-labelWidth)) {
		g.x = float64(max(0, g.width-labelWidth))
		g.vx = -math.Abs(g.vx) * BounceLoss
	}
	if g.y < 0 {
		g.y = 0
		g.vy = math.Abs(g.vy) * BounceLoss
	} else if g.y > float64(max(0, g.height-labelHeight)) {
		g.y = float64(max(0, g.height-labelHeight))
		g.vy = -math.Abs(g.vy) * BounceLoss
	}
}

func main() {
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Ebitengine Boilerplate")
	ebiten.SetTPS(int(FrameRate))

	if err := ebiten.RunGame(NewGame()); err != nil {
		panic(err)
	}
}
