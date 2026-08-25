// Package actor defines every living thing in the game — the player and
// every monster or NPC kind — as data plus the mutable turn-to-turn state
// (position, health, AI mood) that the game loop and AI package operate on.
package actor

import (
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/item"
	"ebe-boilerplate/internal/sprite"
	"ebe-boilerplate/internal/trick"
)

// Kind names a species of actor.
type Kind int

const (
	KindPlayer Kind = iota
	KindWretch
	KindHollowFace
	// KindDrifter is a non-hostile settlement NPC.
	KindDrifter
)

// AIState is the current behavioral mode of a non-player actor.
type AIState int

const (
	// StateIdle has not noticed the player.
	StateIdle AIState = iota
	// StateHunting is actively chasing the player, by sight or memory.
	StateHunting
	// StateFleeing is moving away from the player; set by a successful
	// Distract trick.
	StateFleeing
	// StateDistracted ignores the player without fleeing; set by
	// trick.EffectPassive.
	StateDistracted
	// StateIntimidated is frozen in place; set by a successful Intimidate
	// trick.
	StateIntimidated
)

// Stats are an actor's combat numbers.
type Stats struct {
	HP, MaxHP int
	Attack    int
	Defense   int
}

// Attributes are the five core scores a player character is built from.
// Combat Stats (via DeriveStats) and trick success chance (via
// trick.Resolve's skill parameter) are both derived from these rather than
// set independently, so a class's Attributes are its single source of
// truth.
type Attributes struct {
	Strength     int // drives Attack
	Dexterity    int // drives Defense
	Constitution int // drives MaxHP
	Moxie        int // nerve for confrontation; drives Intimidate's success chance
	Huzpah       int // audacity for misdirection; drives Distract's success chance
}

// DeriveStats computes combat Stats from Attributes.
func DeriveStats(a Attributes) Stats {
	hp := 10 + a.Constitution*2
	return Stats{
		HP:      hp,
		MaxHP:   hp,
		Attack:  a.Strength / 2,
		Defense: a.Dexterity / 4,
	}
}

// Actor is one living thing on a level: the player, a monster, or an NPC.
type Actor struct {
	ID        int
	Kind      Kind
	Name      string // set for the player at character creation; monsters use MonsterDef.Name
	ClassName string // set for the player at character creation; empty for monsters
	Pos       grid.Point
	Stats     Stats
	Dead      bool
	IsPlayer  bool
	Sprite    sprite.ID

	AIState            AIState
	StateTurns         int // turns remaining in AIState, for every state but Idle/Hunting
	LastKnownPlayerPos grid.Point
	MemoryTurns        int // turns Hunting persists after losing direct sight
	Aggro              int // increments on every failed trick attempt

	// Attributes is set for the player at character creation; zero for
	// monsters, which don't perform tricks and have Stats set directly.
	Attributes Attributes

	// Inventory is non-nil only for the player in the MVP.
	Inventory *item.Inventory
	// Equipped is the wielded weapon's item ID, or item.None for unarmed.
	// Meaningful only for the player; monsters always fight unarmed.
	Equipped item.ID
}

// EffectiveAttack is what this actor deals in combat.Resolve. Unarmed (or a
// monster, which never equips anything) uses the flat Stats.Attack set at
// creation. An equipped weapon instead scales off the attribute its
// WeaponClass calls for — Strength for Melee, Dexterity for Ranged — plus
// its flat damage bonus, so switching to a Ranged weapon actually changes
// which attribute matters, not just the number.
func (a *Actor) EffectiveAttack() int {
	def, ok := item.Defs[a.Equipped]
	if !ok || def.Weapon == item.NotWeapon {
		return a.Stats.Attack
	}
	if def.Weapon == item.Ranged {
		return a.Attributes.Dexterity/2 + def.Damage
	}
	return a.Attributes.Strength/2 + def.Damage
}

// AttackRange is how far this actor can reach with its current weapon: 1
// (melee/unarmed adjacency) unless a Ranged weapon is equipped.
func (a *Actor) AttackRange() int {
	def, ok := item.Defs[a.Equipped]
	if !ok || def.Weapon != item.Ranged {
		return 1
	}
	return def.Range
}

// MonsterDef is the static definition of one monster or NPC kind.
type MonsterDef struct {
	Kind            Kind
	Name            string
	Sprite          sprite.ID
	BaseStats       Stats
	SightRadius     int
	Vulnerabilities map[trick.Verb]trick.Effect
}

// Monsters is the table of every non-player actor kind in the game.
var Monsters = map[Kind]MonsterDef{
	KindWretch: {
		Kind: KindWretch, Name: "Wretch", Sprite: sprite.Wretch,
		BaseStats:   Stats{HP: 8, MaxHP: 8, Attack: 3, Defense: 1},
		SightRadius: 6,
		Vulnerabilities: map[trick.Verb]trick.Effect{
			trick.Intimidate: {Kind: trick.EffectFreeze, Duration: 4},
		},
	},
	KindHollowFace: {
		Kind: KindHollowFace, Name: "Hollow Face", Sprite: sprite.HollowFace,
		BaseStats:   Stats{HP: 5, MaxHP: 5, Attack: 4, Defense: 0},
		SightRadius: 8,
		Vulnerabilities: map[trick.Verb]trick.Effect{
			trick.Distract: {Kind: trick.EffectFlee, Duration: 6},
		},
	},
	KindDrifter: {
		Kind: KindDrifter, Name: "Drifter", Sprite: sprite.Drifter,
		BaseStats:       Stats{HP: 1, MaxHP: 1, Attack: 0, Defense: 0},
		SightRadius:     0,
		Vulnerabilities: nil,
	},
}

// Class is a starting archetype the player chooses at character creation:
// its base Attributes (Stats are derived from these, not set directly) and
// whatever components it starts holding.
type Class struct {
	Name          string
	Description   string
	Attributes    Attributes
	StartingItems []item.Stack
}

// Classes is every archetype offered at character creation, in selection
// order.
var Classes = []Class{
	{
		Name:        "Wanderer",
		Description: "A generalist with nothing to lose.",
		Attributes:  Attributes{Strength: 8, Dexterity: 5, Constitution: 5, Moxie: 5, Huzpah: 5},
	},
	{
		Name:        "Scavenger",
		Description: "Frail, but starts stocked for crafting and quick to talk his way out.",
		Attributes:  Attributes{Strength: 6, Dexterity: 6, Constitution: 3, Moxie: 3, Huzpah: 7},
		StartingItems: []item.Stack{
			{ID: item.Rag, Count: 2},
			{ID: item.Bottle, Count: 2},
		},
	},
	{
		Name:        "Brute",
		Description: "Built for the bump-fight and the stare-down, not the con.",
		Attributes:  Attributes{Strength: 12, Dexterity: 8, Constitution: 8, Moxie: 8, Huzpah: 3},
	},
}

// NewPlayer returns a fresh player actor at pos, built from a character
// creation choice: a display name and a Class supplying starting Attributes
// (Stats are derived from them) and any starting inventory.
func NewPlayer(pos grid.Point, name string, class Class) *Actor {
	inv := &item.Inventory{}
	for _, st := range class.StartingItems {
		inv.Add(st.ID, st.Count)
	}
	return &Actor{
		Kind:       KindPlayer,
		Name:       name,
		ClassName:  class.Name,
		Pos:        pos,
		Attributes: class.Attributes,
		Stats:      DeriveStats(class.Attributes),
		IsPlayer:   true,
		Sprite:     sprite.Player,
		Inventory:  inv,
	}
}

// NewMonster returns a fresh actor of kind at pos, with id as its unique
// identity within the level's actor slice.
func NewMonster(kind Kind, pos grid.Point, id int) *Actor {
	def := Monsters[kind]
	return &Actor{
		ID:     id,
		Kind:   kind,
		Pos:    pos,
		Stats:  def.BaseStats,
		Sprite: def.Sprite,
	}
}
