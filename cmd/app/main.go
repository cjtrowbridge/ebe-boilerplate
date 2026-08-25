// Package main is the Backrooms roguelike's entrypoint: it wires the
// procedurally generated sprite set, the turn-based game state, the camera,
// and input polling into an ebiten.Game.
package main

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"ebe-boilerplate/internal/game"
	"ebe-boilerplate/internal/input"
	"ebe-boilerplate/internal/render"
	"ebe-boilerplate/internal/sprite"
	"ebe-boilerplate/internal/ui"
)

const (
	TileSize     = 16
	ViewW, ViewH = 48, 30
	ScreenWidth  = ViewW * TileSize
	HUDHeight    = 120
	ScreenHeight = ViewH*TileSize + HUDHeight
	FrameRate    = 60
)

// Game implements ebiten.Game for the roguelike.
type Game struct {
	state   *game.State
	sprites sprite.Set
	cam     render.Camera
}

// NewGame builds a fresh run.
func NewGame() *Game {
	return &Game{
		sprites: sprite.Generate(TileSize),
		state:   game.NewGame(uint64(time.Now().UnixNano())),
		cam:     render.Camera{ViewW: ViewW, ViewH: ViewH},
	}
}

// Update advances the game by at most one command per tick, so a keypress
// advances exactly one turn. While character creation is in progress, typed
// characters are also fed to the name field every tick.
func (g *Game) Update() error {
	if g.state.Mode == game.ModeCharacterCreation {
		g.state.FeedText(input.TypedChars(), input.Backspace())
	}

	if cmd, ok := input.Poll(); ok {
		g.state.HandleCommand(cmd)
	}

	if g.state.Level != nil {
		g.cam.CenterOn(g.state.Player.Pos, g.state.Level.Terrain.W, g.state.Level.Terrain.H)
	}
	return nil
}

// Draw renders the current frame: the map viewport, any open modal, then
// the HUD strip — or, before a run has started, the character-creation
// screen.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.state.Mode == game.ModeCharacterCreation {
		ui.DrawCharacterCreation(screen, g.state)
		return
	}

	render.Draw(screen, g.state, g.sprites, g.cam, TileSize)

	switch g.state.Mode {
	case game.ModeInventory:
		ui.DrawInventory(screen, g.state)
	case game.ModeCrafting:
		ui.DrawCrafting(screen, g.state)
	case game.ModeHelp:
		ui.DrawHelp(screen)
	case game.ModeCharacterSheet:
		ui.DrawCharacterSheet(screen, g.state)
	}

	ui.Draw(screen, g.state, ViewH*TileSize)
}

// Layout returns the fixed screen size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func main() {
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowTitle("Backrooms")
	ebiten.SetTPS(FrameRate)

	if err := ebiten.RunGame(NewGame()); err != nil {
		panic(err)
	}
}
