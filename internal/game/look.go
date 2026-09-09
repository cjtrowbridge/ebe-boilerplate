package game

import (
	"fmt"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/dungeon"
	"ebe-boilerplate/internal/input"
	"ebe-boilerplate/internal/item"
)

// enterLook opens ModeLook with the cursor starting on the player.
func (s *State) enterLook() {
	s.Mode = ModeLook
	s.LookCursor = s.Player.Pos
	s.updateLookText()
}

func (s *State) handleLookCommand(cmd input.Command) {
	switch cmd.Type {
	case input.CmdMove:
		dest := s.LookCursor.Add(cmd.Dir)
		if s.Level.Terrain.InBounds(dest) {
			s.LookCursor = dest
			s.updateLookText()
		}
	case input.CmdLook, input.CmdCancel:
		s.Mode = ModePlaying
	}
}

// updateLookText describes whatever occupies LookCursor: an actor, an item,
// or bare terrain, qualified by whether the cell is currently visible,
// remembered, or never seen.
func (s *State) updateLookText() {
	p := s.LookCursor
	idx := s.Level.idx(p)
	if !s.Level.Explored[idx] {
		s.LookText = "You see nothing there."
		return
	}

	visible := s.Level.Visible[idx]
	suffix := ""
	if !visible {
		suffix = " (remembered)"
	}

	if a := s.Level.ActorAt(p); a != nil && visible {
		if a.IsPlayer {
			s.LookText = "Yourself."
			return
		}
		def := actor.Monsters[a.Kind]
		s.LookText = fmt.Sprintf("%s — %s, HP %d/%d%s", def.Name, stateLabel(a.AIState), a.Stats.HP, a.Stats.MaxHP, suffix)
		return
	}

	if it := s.Level.ItemAt(p); it != nil {
		s.LookText = fmt.Sprintf("%s%s", item.Defs[it.ID].Name, suffix)
		return
	}

	s.LookText = fmt.Sprintf("%s%s", terrainLabel(s.Level.Terrain.At(p)), suffix)
}

func terrainLabel(t dungeon.Tile) string {
	switch t {
	case dungeon.TileWall:
		return "A stained wall."
	case dungeon.TileStairsDown:
		return "A stairwell leading down."
	default:
		return "Bare floor."
	}
}

func stateLabel(st actor.AIState) string {
	switch st {
	case actor.StateHunting:
		return "hunting you"
	case actor.StateFleeing:
		return "fleeing"
	case actor.StateDistracted:
		return "distracted"
	case actor.StateIntimidated:
		return "frozen with fear"
	default:
		return "unaware of you"
	}
}
