package game

import (
	"strings"
	"unicode"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/input"
)

// handleCreationCommand applies one input Command while Mode ==
// ModeCharacterCreation. Movement only cycles the class list while that
// list has focus, so typing a name's letters never also moves the cursor.
func (s *State) handleCreationCommand(cmd input.Command) {
	switch cmd.Type {
	case input.CmdMove:
		if s.CreationFocus == 0 && cmd.Dir.Y != 0 {
			s.cycleClass(cmd.Dir.Y)
		}
	case input.CmdTab:
		s.CreationFocus = 1 - s.CreationFocus
	case input.CmdConfirm:
		s.FinishCreation()
	}
}

func (s *State) cycleClass(dy int) {
	n := len(actor.Classes)
	s.CreationClass = ((s.CreationClass+dy)%n + n) % n
}

// FeedText appends typed characters (and applies backspace) to the name
// field. It is a no-op outside ModeCharacterCreation or while the class
// list has focus, so raw keyboard text never leaks into gameplay.
func (s *State) FeedText(chars []rune, backspace bool) {
	if s.Mode != ModeCharacterCreation || s.CreationFocus != 1 {
		return
	}
	if backspace && len(s.CreationName) > 0 {
		s.CreationName = s.CreationName[:len(s.CreationName)-1]
	}
	for _, r := range chars {
		if len(s.CreationName) >= maxNameLen {
			break
		}
		if unicode.IsPrint(r) {
			s.CreationName = append(s.CreationName, r)
		}
	}
}

// FinishCreation builds the player from the chosen class and typed name,
// then enters depth 1. It is safe to call more than once only from
// ModeCharacterCreation; later calls are no-ops.
func (s *State) FinishCreation() {
	if s.Mode != ModeCharacterCreation {
		return
	}

	class := actor.Classes[s.CreationClass]
	name := strings.TrimSpace(string(s.CreationName))
	if name == "" {
		name = "Nameless " + class.Name
	}

	s.Player = actor.NewPlayer(grid.Point{}, name, class)
	s.Mode = ModePlaying
	s.enterDepth(1)
	s.logf("Welcome to the Backrooms, %s.", name)
}
