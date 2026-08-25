// Package input translates raw keyboard state into game-agnostic Commands.
// It has no notion of game modes or turns; the caller decides what a
// Command means (a move, or a menu-cursor step) based on its own state.
package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"ebe-boilerplate/internal/grid"
)

// CmdType names the kind of command a keypress produced.
type CmdType int

const (
	CmdNone CmdType = iota
	CmdMove
	CmdWait
	CmdPickUp
	CmdDescend
	CmdDistract
	CmdIntimidate
	CmdRangedAttack
	CmdToggleInventory
	CmdToggleCrafting
	CmdLook
	CmdToggleHelp
	CmdCharacterSheet
	CmdConfirm
	CmdCancel
	CmdTab
)

// Command is one player input event.
type Command struct {
	Type CmdType
	Dir  grid.Point // only set when Type == CmdMove
}

var moveKeys = map[ebiten.Key]grid.Point{
	ebiten.KeyArrowUp:    {X: 0, Y: -1},
	ebiten.KeyArrowDown:  {X: 0, Y: 1},
	ebiten.KeyArrowLeft:  {X: -1, Y: 0},
	ebiten.KeyArrowRight: {X: 1, Y: 0},

	// vi keys, including diagonals.
	ebiten.KeyK: {X: 0, Y: -1},
	ebiten.KeyJ: {X: 0, Y: 1},
	ebiten.KeyH: {X: -1, Y: 0},
	ebiten.KeyL: {X: 1, Y: 0},
	ebiten.KeyY: {X: -1, Y: -1},
	ebiten.KeyU: {X: 1, Y: -1},
	ebiten.KeyB: {X: -1, Y: 1},
	ebiten.KeyN: {X: 1, Y: 1},

	// numpad, matching the vi-key layout with 5 as wait (handled separately).
	ebiten.KeyKP8: {X: 0, Y: -1},
	ebiten.KeyKP2: {X: 0, Y: 1},
	ebiten.KeyKP4: {X: -1, Y: 0},
	ebiten.KeyKP6: {X: 1, Y: 0},
	ebiten.KeyKP7: {X: -1, Y: -1},
	ebiten.KeyKP9: {X: 1, Y: -1},
	ebiten.KeyKP1: {X: -1, Y: 1},
	ebiten.KeyKP3: {X: 1, Y: 1},
}

var waitKeys = []ebiten.Key{ebiten.KeyPeriod, ebiten.Key5, ebiten.KeyKP5}

// Poll returns at most one Command for this call, so a 60 TPS Update loop
// still advances exactly one game turn per keypress rather than repeating
// while a key is held.
func Poll() (Command, bool) {
	for key, dir := range moveKeys {
		if inpututil.IsKeyJustPressed(key) {
			return Command{Type: CmdMove, Dir: dir}, true
		}
	}
	for _, key := range waitKeys {
		if inpututil.IsKeyJustPressed(key) {
			return Command{Type: CmdWait}, true
		}
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyG):
		return Command{Type: CmdPickUp}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyComma):
		return Command{Type: CmdDescend}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyT):
		return Command{Type: CmdDistract}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyF):
		return Command{Type: CmdIntimidate}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyR):
		return Command{Type: CmdRangedAttack}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyI):
		return Command{Type: CmdToggleInventory}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyC):
		return Command{Type: CmdToggleCrafting}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyX):
		return Command{Type: CmdLook}, true
	case inpututil.IsKeyJustPressed(ebiten.KeySlash):
		return Command{Type: CmdToggleHelp}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyV):
		return Command{Type: CmdCharacterSheet}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		return Command{Type: CmdConfirm}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		return Command{Type: CmdCancel}, true
	case inpututil.IsKeyJustPressed(ebiten.KeyTab):
		return Command{Type: CmdTab}, true
	}

	return Command{}, false
}

// TypedChars returns the printable characters typed since the last call,
// for free-text entry such as the character-creation name field.
func TypedChars() []rune {
	return ebiten.AppendInputChars(nil)
}

// Backspace reports whether Backspace was just pressed, for editing
// free-text entry alongside TypedChars.
func Backspace() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeyBackspace)
}
