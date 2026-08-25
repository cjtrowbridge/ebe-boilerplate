// Package game owns the turn loop and top-level state machine: the current
// level (terrain plus actors and items), the player, and how a player
// Command becomes a resolved turn — including every monster's reply.
package game

import (
	"fmt"
	"math/rand/v2"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/biome"
	"ebe-boilerplate/internal/dungeon"
	"ebe-boilerplate/internal/fov"
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/item"
)

// playerSightRadius is how far the player can see; monster SightRadius is
// defined per kind in actor.MonsterDef.
const playerSightRadius = 8

// Mode is what the player's input currently controls.
type Mode int

const (
	// ModeCharacterCreation is the initial mode: no Level or Player exists
	// yet until it completes.
	ModeCharacterCreation Mode = iota
	ModePlaying
	ModeInventory
	ModeCrafting
	ModeLook
	ModeHelp
	ModeCharacterSheet
	ModeGameOver
)

// maxNameLen caps how long a typed character name can be.
const maxNameLen = 16

// throwRange is how far a Distract attempt can reach; Intimidate always
// requires melee adjacency.
const throwRange = 5

// logLimit is how many messages the HUD keeps.
const logLimit = 6

// Level is one floor: terrain plus the actors and items living on it, plus
// what the player has seen. It satisfies ai.World.
type Level struct {
	Terrain *dungeon.Level
	Biome   biome.Def
	Actors  []*actor.Actor
	Items   []*item.Instance

	Explored []bool
	Visible  []bool
}

func newLevel(def biome.Def, rng *rand.Rand) *Level {
	terrain := dungeon.Generate(def.DungeonCfg, rng)
	l := &Level{
		Terrain:  terrain,
		Biome:    def,
		Explored: make([]bool, terrain.W*terrain.H),
		Visible:  make([]bool, terrain.W*terrain.H),
	}
	return l
}

func (l *Level) idx(p grid.Point) int { return p.Y*l.Terrain.W + p.X }

// Walkable satisfies ai.World: terrain must be passable and unoccupied.
func (l *Level) Walkable(p grid.Point) bool {
	return l.Terrain.Walkable(p) && l.ActorAt(p) == nil
}

// Opaque satisfies ai.World.
func (l *Level) Opaque(p grid.Point) bool { return l.Terrain.Opaque(p) }

// ActorAt returns the live actor occupying p, or nil.
func (l *Level) ActorAt(p grid.Point) *actor.Actor {
	for _, a := range l.Actors {
		if !a.Dead && a.Pos == p {
			return a
		}
	}
	return nil
}

// ItemAt returns the item instance lying at p, or nil.
func (l *Level) ItemAt(p grid.Point) *item.Instance {
	for _, it := range l.Items {
		if it.Pos == p {
			return it
		}
	}
	return nil
}

// State is the whole game: the current level, the player, and everything
// needed to render and drive one more turn.
type State struct {
	RNG    *rand.Rand
	Level  *Level
	Player *actor.Actor
	Depth  int
	Mode   Mode
	Log    []string

	// Cursor is the selection index for the Inventory/Crafting modals.
	Cursor int

	// LookCursor is the examined cell while Mode == ModeLook.
	LookCursor grid.Point
	// LookText describes whatever is under LookCursor.
	LookText string

	// CreationName is the name typed so far in ModeCharacterCreation.
	CreationName []rune
	// CreationClass indexes actor.Classes for the currently highlighted
	// choice in ModeCharacterCreation.
	CreationClass int
	// CreationFocus is 0 for the class list (arrow keys cycle it) or 1 for
	// the name field (typing appends to it), so the two never fight over
	// the same keys.
	CreationFocus int
}

// NewGame starts a fresh run in ModeCharacterCreation; the level and player
// are not built until character creation completes (see FinishCreation).
func NewGame(seed uint64) *State {
	rng := rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))
	return &State{RNG: rng, Mode: ModeCharacterCreation}
}

func (s *State) enterDepth(depth int) {
	def := biome.Pick(depth)
	level := newLevel(def, s.RNG)

	player := s.Player
	player.Pos = level.Terrain.Entrance
	level.Actors = append(level.Actors, player)

	spawnMonsters(level, def, s.RNG, player.Pos)
	spawnItems(level, def, s.RNG, player.Pos)

	s.Level = level
	s.Player = player
	s.Depth = depth
	s.recomputeFOV()
}

func spawnMonsters(l *Level, def biome.Def, rng *rand.Rand, avoid grid.Point) {
	n := def.MonsterCount[0]
	if spread := def.MonsterCount[1] - def.MonsterCount[0]; spread > 0 {
		n += rng.IntN(spread + 1)
	}
	nextID := 1
	for range n {
		kind, ok := def.PickMonster(rng)
		if !ok {
			return
		}
		pos, ok := l.Terrain.RandomFloor(rng, func(p grid.Point) bool {
			return p == avoid || l.ActorAt(p) != nil
		})
		if !ok {
			return
		}
		l.Actors = append(l.Actors, actor.NewMonster(kind, pos, nextID))
		nextID++
	}
}

func spawnItems(l *Level, def biome.Def, rng *rand.Rand, avoid grid.Point) {
	n := def.ItemCount[0]
	if spread := def.ItemCount[1] - def.ItemCount[0]; spread > 0 {
		n += rng.IntN(spread + 1)
	}
	for range n {
		id, ok := def.PickItem(rng)
		if !ok {
			return
		}
		pos, ok := l.Terrain.RandomFloor(rng, func(p grid.Point) bool {
			return p == avoid || l.ItemAt(p) != nil
		})
		if !ok {
			return
		}
		l.Items = append(l.Items, &item.Instance{ID: id, Pos: pos})
	}
}

func (s *State) descend() {
	s.enterDepth(s.Depth + 1)
	s.logf("You descend into %s.", s.Level.Biome.Name)
}

func (s *State) logf(format string, args ...any) {
	s.Log = append(s.Log, fmt.Sprintf(format, args...))
	if len(s.Log) > logLimit {
		s.Log = s.Log[len(s.Log)-logLimit:]
	}
}

func (s *State) recomputeFOV() {
	l := s.Level
	for i := range l.Visible {
		l.Visible[i] = false
	}
	visit := func(p grid.Point) {
		if !l.Terrain.InBounds(p) {
			return
		}
		i := l.idx(p)
		l.Visible[i] = true
		l.Explored[i] = true
	}
	fov.Compute(s.Player.Pos, playerSightRadius, l.Opaque, visit)
}
