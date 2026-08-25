// Package ai decides what one non-player actor does on its turn: chase,
// flee, freeze, wander, or attack, based on its AIState and whether it can
// currently see the player.
package ai

import (
	"math/rand/v2"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/fov"
	"ebe-boilerplate/internal/grid"
)

// World is the read-only view of the level an AI decision needs. It is
// defined here, not in package game, so ai never imports game.
type World interface {
	Walkable(grid.Point) bool
	Opaque(grid.Point) bool
	ActorAt(grid.Point) *actor.Actor
}

// ActionType is what a decided Action does.
type ActionType int

const (
	ActionWait ActionType = iota
	ActionMove
	ActionAttack
)

// Action is the single thing a mob does on its turn.
type Action struct {
	Type ActionType
	Dir  grid.Point // step delta for ActionMove; ignored for the rest
}

// Decide updates mob's AI state in place for this turn and returns the
// action the caller should apply.
func Decide(mob, player *actor.Actor, w World, rng *rand.Rand) Action {
	def := actor.Monsters[mob.Kind]

	canSee := false
	if def.SightRadius > 0 && mob.Pos.Chebyshev(player.Pos) <= def.SightRadius {
		fov.Compute(mob.Pos, def.SightRadius, w.Opaque, func(p grid.Point) {
			if p == player.Pos {
				canSee = true
			}
		})
	}
	if canSee {
		mob.LastKnownPlayerPos = player.Pos
		mob.MemoryTurns = def.SightRadius
	}

	switch mob.AIState {
	case actor.StateIntimidated:
		return expireOrWait(mob)

	case actor.StateDistracted:
		return expireOrWait(mob)

	case actor.StateFleeing:
		if mob.StateTurns--; mob.StateTurns <= 0 {
			mob.AIState = actor.StateIdle
		}
		return fleeAction(mob, player, w)

	case actor.StateHunting:
		if canSee {
			mob.MemoryTurns = def.SightRadius
		} else if mob.MemoryTurns > 0 {
			mob.MemoryTurns--
		}
		if canSee || mob.MemoryTurns > 0 {
			return huntAction(mob, player, w, canSee)
		}
		mob.AIState = actor.StateIdle
		return Action{Type: ActionWait}

	default: // actor.StateIdle
		if canSee {
			mob.AIState = actor.StateHunting
			return huntAction(mob, player, w, true)
		}
		return Action{Type: ActionWait}
	}
}

// expireOrWait counts down a fixed-duration state (Intimidated/Distracted),
// returning to Idle once it runs out, and always returns ActionWait since
// both states ignore the player entirely while active.
func expireOrWait(mob *actor.Actor) Action {
	if mob.StateTurns--; mob.StateTurns <= 0 {
		mob.AIState = actor.StateIdle
	}
	return Action{Type: ActionWait}
}

// huntAction attacks if adjacent and visible, otherwise steps toward the
// player's current position (if visible) or last known position (if
// chasing from memory), and waits if the destination is blocked by another
// actor or unwalkable terrain.
func huntAction(mob, player *actor.Actor, w World, canSee bool) Action {
	if canSee && mob.Pos.Adjacent(player.Pos) {
		return Action{Type: ActionAttack, Dir: player.Pos.Sub(mob.Pos)}
	}

	target := mob.LastKnownPlayerPos
	if canSee {
		target = player.Pos
	}
	return stepToward(mob, target, w)
}

// fleeAction steps away from the player by inverting the greedy chase
// direction grid.Point.Sign would normally produce toward them.
func fleeAction(mob, player *actor.Actor, w World) Action {
	dir := mob.Pos.Sign(player.Pos)
	dir.X, dir.Y = -dir.X, -dir.Y
	return stepIfClear(mob, dir, w)
}

func stepToward(mob *actor.Actor, target grid.Point, w World) Action {
	return stepIfClear(mob, mob.Pos.Sign(target), w)
}

func stepIfClear(mob *actor.Actor, dir grid.Point, w World) Action {
	if dir.X == 0 && dir.Y == 0 {
		return Action{Type: ActionWait}
	}
	dest := mob.Pos.Add(dir)
	if !w.Walkable(dest) || w.ActorAt(dest) != nil {
		return Action{Type: ActionWait}
	}
	return Action{Type: ActionMove, Dir: dir}
}
