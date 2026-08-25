package game

import (
	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/ai"
	"ebe-boilerplate/internal/combat"
	"ebe-boilerplate/internal/craft"
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/input"
	"ebe-boilerplate/internal/item"
	"ebe-boilerplate/internal/trick"
)

// HandleCommand applies one player input. In ModePlaying, a command that
// consumes a turn also runs every monster's turn and recomputes FOV
// afterward; menu navigation in ModeInventory/ModeCrafting never consumes a
// turn.
func (s *State) HandleCommand(cmd input.Command) {
	if s.Mode == ModeGameOver {
		return
	}

	switch s.Mode {
	case ModeCharacterCreation:
		s.handleCreationCommand(cmd)
		return
	case ModeInventory:
		s.handleInventoryCommand(cmd)
		return
	case ModeCrafting:
		s.handleCraftingCommand(cmd)
		return
	case ModeLook:
		s.handleLookCommand(cmd)
		return
	case ModeHelp:
		if cmd.Type == input.CmdToggleHelp || cmd.Type == input.CmdCancel {
			s.Mode = ModePlaying
		}
		return
	case ModeCharacterSheet:
		if cmd.Type == input.CmdCharacterSheet || cmd.Type == input.CmdCancel {
			s.Mode = ModePlaying
		}
		return
	}

	turnUsed := s.handlePlayingCommand(cmd)
	if !turnUsed {
		return
	}

	s.runMonsterTurns()
	s.recomputeFOV()

	if s.Player.Stats.HP <= 0 {
		s.Mode = ModeGameOver
		s.logf("You died.")
	}
}

func (s *State) handlePlayingCommand(cmd input.Command) (turnUsed bool) {
	switch cmd.Type {
	case input.CmdMove:
		return s.tryMove(cmd.Dir)
	case input.CmdWait:
		return true
	case input.CmdPickUp:
		return s.pickUp()
	case input.CmdDescend:
		if s.Player.Pos == s.Level.Terrain.StairsDown {
			s.descend()
		} else {
			s.logf("There are no stairs here.")
		}
		return false
	case input.CmdDistract:
		return s.attemptTrick(trick.Distract)
	case input.CmdIntimidate:
		return s.attemptTrick(trick.Intimidate)
	case input.CmdRangedAttack:
		return s.rangedAttack()
	case input.CmdToggleInventory:
		s.Mode = ModeInventory
		s.Cursor = 0
		return false
	case input.CmdToggleCrafting:
		s.Mode = ModeCrafting
		s.Cursor = 0
		return false
	case input.CmdLook:
		s.enterLook()
		return false
	case input.CmdToggleHelp:
		s.Mode = ModeHelp
		return false
	case input.CmdCharacterSheet:
		s.Mode = ModeCharacterSheet
		return false
	}
	return false
}

func (s *State) tryMove(dir grid.Point) bool {
	dest := s.Player.Pos.Add(dir)
	if !s.Level.Terrain.Walkable(dest) {
		return false
	}
	if target := s.Level.ActorAt(dest); target != nil {
		res := combat.Resolve(s.Player, target, s.RNG)
		def := actor.Monsters[target.Kind]
		if res.Defeated {
			s.logf("You strike the %s for %d and kill it.", def.Name, res.Damage)
		} else {
			s.logf("You strike the %s for %d.", def.Name, res.Damage)
		}
		return true
	}
	s.Player.Pos = dest
	return true
}

// rangedAttack fires the player's equipped Ranged weapon at the nearest
// visible hostile within its range. It requires a Ranged weapon to be
// equipped; a Melee weapon or bare fists must bump-attack instead.
func (s *State) rangedAttack() bool {
	def := item.Defs[s.Player.Equipped]
	if def.Weapon != item.Ranged {
		s.logf("You have no ranged weapon equipped.")
		return false
	}

	target := s.findAttackTarget(s.Player.AttackRange())
	if target == nil {
		s.logf("Nothing in range.")
		return false
	}

	res := combat.Resolve(s.Player, target, s.RNG)
	mdef := actor.Monsters[target.Kind]
	if res.Defeated {
		s.logf("You hit the %s with the %s for %d and kill it.", mdef.Name, def.Name, res.Damage)
	} else {
		s.logf("You hit the %s with the %s for %d.", mdef.Name, def.Name, res.Damage)
	}
	return true
}

// findAttackTarget returns the nearest visible hostile within maxRange, or
// nil if none qualifies.
func (s *State) findAttackTarget(maxRange int) *actor.Actor {
	var best *actor.Actor
	bestDist := maxRange + 1
	for _, a := range s.Level.Actors {
		if a.Dead || a.IsPlayer {
			continue
		}
		dist := s.Player.Pos.Chebyshev(a.Pos)
		if dist > maxRange || dist >= bestDist {
			continue
		}
		if !s.Level.Visible[s.Level.idx(a.Pos)] {
			continue
		}
		best, bestDist = a, dist
	}
	return best
}

func (s *State) pickUp() bool {
	it := s.Level.ItemAt(s.Player.Pos)
	if it == nil {
		s.logf("There's nothing here to pick up.")
		return false
	}
	def := item.Defs[it.ID]
	s.Player.Inventory.Add(it.ID, 1)
	s.removeItemInstance(it)
	s.logf("You pick up %s.", def.Name)
	return true
}

func (s *State) removeItemInstance(target *item.Instance) {
	items := s.Level.Items
	for i, it := range items {
		if it == target {
			s.Level.Items = append(items[:i], items[i+1:]...)
			return
		}
	}
}

// attemptTrick finds the nearest valid living target for verb (adjacent for
// Intimidate, within throwRange and visible for Distract, which also
// requires and consumes a Flare) and resolves the trick against it.
func (s *State) attemptTrick(verb trick.Verb) bool {
	if verb == trick.Distract && s.Player.Inventory.Count(item.Flare) == 0 {
		s.logf("You have nothing to distract with.")
		return false
	}

	target := s.findTrickTarget(verb)
	if target == nil {
		s.logf("There's nothing nearby to try that on.")
		return false
	}

	if verb == trick.Distract {
		s.Player.Inventory.Remove(item.Flare, 1)
	}

	def := actor.Monsters[target.Kind]
	outcome := trick.Resolve(def.Vulnerabilities, verb, def.Name, s.skillFor(verb), s.RNG)
	s.logf("%s", outcome.Message)

	if !outcome.Success {
		target.AIState = actor.StateHunting
		target.Aggro++
		return true
	}

	switch outcome.Effect.Kind {
	case trick.EffectFlee:
		target.AIState = actor.StateFleeing
	case trick.EffectFreeze:
		target.AIState = actor.StateIntimidated
	case trick.EffectPassive:
		target.AIState = actor.StateDistracted
	}
	target.StateTurns = outcome.Effect.Duration
	return true
}

// skillFor returns the attribute governing verb's success chance: Huzpah
// (nerve for misdirection) for Distract, Moxie (nerve for confrontation)
// for Intimidate.
func (s *State) skillFor(verb trick.Verb) int {
	if verb == trick.Distract {
		return s.Player.Attributes.Huzpah
	}
	return s.Player.Attributes.Moxie
}

func (s *State) findTrickTarget(verb trick.Verb) *actor.Actor {
	maxRange := throwRange
	if verb == trick.Intimidate {
		maxRange = 1
	}
	return s.findAttackTarget(maxRange)
}

func (s *State) runMonsterTurns() {
	for _, a := range s.Level.Actors {
		if a.Dead || a.IsPlayer {
			continue
		}
		action := ai.Decide(a, s.Player, s.Level, s.RNG)
		s.applyMonsterAction(a, action)
	}
}

func (s *State) applyMonsterAction(a *actor.Actor, action ai.Action) {
	switch action.Type {
	case ai.ActionMove:
		a.Pos = a.Pos.Add(action.Dir)
	case ai.ActionAttack:
		res := combat.Resolve(a, s.Player, s.RNG)
		def := actor.Monsters[a.Kind]
		s.logf("The %s hits you for %d.", def.Name, res.Damage)
	}
}

func (s *State) handleInventoryCommand(cmd input.Command) {
	stacks := s.Player.Inventory.Stacks
	switch cmd.Type {
	case input.CmdMove:
		s.moveCursor(cmd.Dir.Y, len(stacks))
	case input.CmdConfirm:
		s.toggleEquip(stacks)
	case input.CmdToggleInventory, input.CmdCancel:
		s.Mode = ModePlaying
	}
}

// toggleEquip equips the selected stack's item if it's a weapon, or
// unequips it if it's already worn. Non-weapon items are unaffected.
func (s *State) toggleEquip(stacks []item.Stack) {
	if s.Cursor < 0 || s.Cursor >= len(stacks) {
		return
	}
	id := stacks[s.Cursor].ID
	def := item.Defs[id]
	if def.Weapon == item.NotWeapon {
		return
	}
	if s.Player.Equipped == id {
		s.Player.Equipped = item.None
		s.logf("You put away the %s.", def.Name)
		return
	}
	s.Player.Equipped = id
	s.logf("You equip the %s.", def.Name)
}

func (s *State) handleCraftingCommand(cmd input.Command) {
	recipes := craft.Available(s.Player.Inventory)
	switch cmd.Type {
	case input.CmdMove:
		s.moveCursor(cmd.Dir.Y, len(recipes))
	case input.CmdConfirm:
		if s.Cursor >= 0 && s.Cursor < len(recipes) {
			r := recipes[s.Cursor]
			if craft.Craft(s.Player.Inventory, r) {
				s.logf("You craft %s.", r.Name)
				s.Cursor = 0
			}
		}
	case input.CmdToggleCrafting, input.CmdCancel:
		s.Mode = ModePlaying
	}
}

func (s *State) moveCursor(dy, n int) {
	if n == 0 {
		s.Cursor = 0
		return
	}
	s.Cursor += dy
	if s.Cursor < 0 {
		s.Cursor = n - 1
	}
	if s.Cursor >= n {
		s.Cursor = 0
	}
}
