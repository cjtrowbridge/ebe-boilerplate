// Package item defines the kinds of pickups the game world can hold — raw
// components, craftable results, and consumables — plus the player's
// inventory of them and the on-floor instances a level places.
package item

import (
	"ebe-boilerplate/internal/grid"
	"ebe-boilerplate/internal/sprite"
	"ebe-boilerplate/internal/trick"
)

// ID names one item definition.
type ID int

const (
	None ID = iota
	Rag
	Bottle
	Flare
	Pipe
	ThrownBolts
)

// Kind categorizes how an item is used.
type Kind int

const (
	// KindComponent is only useful as a crafting input.
	KindComponent Kind = iota
	// KindCraftable is produced by a recipe; may also be a component of a
	// deeper recipe in the future.
	KindCraftable
	// KindConsumable is spent when used, typically as a trick item.
	KindConsumable
	// KindWeapon can be equipped; see Def.Weapon for its melee/ranged class.
	KindWeapon
)

// WeaponClass is which attribute and combat.Resolve path a weapon uses.
type WeaponClass int

const (
	// NotWeapon means the item cannot be equipped.
	NotWeapon WeaponClass = iota
	// Melee weapons scale off the wielder's Strength and only reach an
	// adjacent target, same as unarmed attacks.
	Melee
	// Ranged weapons scale off the wielder's Dexterity and reach up to
	// Def.Range tiles, provided the target is visible.
	Ranged
)

// Def is the static definition of one item.
type Def struct {
	ID        ID
	Name      string
	Kind      Kind
	Sprite    sprite.ID
	Verb      trick.Verb // meaningful only when Kind == KindConsumable
	Stackable bool

	// Weapon, Damage, and Range are meaningful only when Kind == KindWeapon.
	Weapon WeaponClass
	Damage int // flat bonus added to the wielder's attribute-derived attack
	Range  int // tiles a Ranged weapon can reach; ignored for Melee
}

// Defs is the table of every item in the game.
var Defs = map[ID]Def{
	Rag: {
		ID: Rag, Name: "Damp Rag", Kind: KindComponent,
		Sprite: sprite.ItemRag, Stackable: true,
	},
	Bottle: {
		ID: Bottle, Name: "Glass Bottle", Kind: KindComponent,
		Sprite: sprite.ItemBottle, Stackable: true,
	},
	Flare: {
		ID: Flare, Name: "Noisemaker Flare", Kind: KindConsumable,
		Sprite: sprite.ItemFlare, Verb: trick.Distract, Stackable: true,
	},
	Pipe: {
		ID: Pipe, Name: "Rusty Pipe", Kind: KindWeapon,
		Sprite: sprite.ItemPipe, Weapon: Melee, Damage: 3,
	},
	ThrownBolts: {
		ID: ThrownBolts, Name: "Handful of Bolts", Kind: KindWeapon,
		Sprite: sprite.ItemBolts, Weapon: Ranged, Damage: 2, Range: 6,
	},
}

// Stack is a quantity of one item, used both in an Inventory and as a
// recipe's ingredient list entry.
type Stack struct {
	ID    ID
	Count int
}

// Inventory holds the stacks a player is carrying.
type Inventory struct {
	Stacks []Stack
}

// Add increases the held count of id by n, merging into an existing stack.
func (inv *Inventory) Add(id ID, n int) {
	if n <= 0 {
		return
	}
	for i := range inv.Stacks {
		if inv.Stacks[i].ID == id {
			inv.Stacks[i].Count += n
			return
		}
	}
	inv.Stacks = append(inv.Stacks, Stack{ID: id, Count: n})
}

// Remove decreases the held count of id by n, dropping the stack once it
// reaches zero. It reports false and leaves the inventory unchanged if fewer
// than n are held.
func (inv *Inventory) Remove(id ID, n int) bool {
	if inv.Count(id) < n {
		return false
	}
	for i := range inv.Stacks {
		if inv.Stacks[i].ID == id {
			inv.Stacks[i].Count -= n
			if inv.Stacks[i].Count == 0 {
				inv.Stacks = append(inv.Stacks[:i], inv.Stacks[i+1:]...)
			}
			return true
		}
	}
	return false
}

// Count reports how many of id are held.
func (inv *Inventory) Count(id ID) int {
	for _, st := range inv.Stacks {
		if st.ID == id {
			return st.Count
		}
	}
	return 0
}

// Instance is one item lying on a level's floor.
type Instance struct {
	ID  ID
	Pos grid.Point
}
