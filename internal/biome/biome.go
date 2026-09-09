// Package biome defines the theme of one kind of level: its dungeon
// generation parameters, tile art, and what monsters and items spawn on it.
// Adding a new biome is adding a new Def and an entry in ForDepth — the game
// loop, renderer, and AI never special-case a specific biome by name.
package biome

import (
	"math/rand/v2"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/dungeon"
	"ebe-boilerplate/internal/item"
	"ebe-boilerplate/internal/sprite"
)

// Kind distinguishes a hostile level from a safe one.
type Kind int

const (
	KindHostile Kind = iota
	KindSettlement
)

// SpawnEntry is one monster kind's weight in a biome's spawn table; higher
// weights spawn more often relative to the others.
type SpawnEntry struct {
	MonsterKind actor.Kind
	Weight      int
}

// ItemSpawnEntry is one item kind's weight in a biome's floor spawn table.
type ItemSpawnEntry struct {
	ItemID item.ID
	Weight int
}

// TileSprites maps a biome's terrain onto art. Floor and Wall may list
// several variants; the renderer picks among them deterministically per
// cell so a floor doesn't look perfectly uniform.
type TileSprites struct {
	Floor  []sprite.ID
	Wall   []sprite.ID
	Stairs sprite.ID
}

// Def is the static definition of one biome.
type Def struct {
	Name       string
	Kind       Kind
	DungeonCfg dungeon.Config

	Tiles TileSprites

	Monsters     []SpawnEntry
	MonsterCount [2]int // [min, max] monsters spawned on a floor

	Items     []ItemSpawnEntry
	ItemCount [2]int // [min, max] item instances spawned on a floor
}

// YellowRooms is the game's first fully realized biome: a hostile floor of
// stained yellow rooms and corridors.
var YellowRooms = Def{
	Name: "Yellow Rooms",
	Kind: KindHostile,

	DungeonCfg: dungeon.DefaultConfig(),

	Tiles: TileSprites{
		Floor:  []sprite.ID{sprite.FloorA, sprite.FloorB},
		Wall:   []sprite.ID{sprite.Wall},
		Stairs: sprite.Stairs,
	},

	Monsters: []SpawnEntry{
		{MonsterKind: actor.KindWretch, Weight: 3},
		{MonsterKind: actor.KindHollowFace, Weight: 2},
	},
	MonsterCount: [2]int{4, 8},

	Items: []ItemSpawnEntry{
		{ItemID: item.Rag, Weight: 5},
		{ItemID: item.Bottle, Weight: 5},
		{ItemID: item.Pipe, Weight: 2},
		{ItemID: item.ThrownBolts, Weight: 2},
	},
	ItemCount: [2]int{3, 6},
}

// SafeHouse proves out the settlement architecture: no hostile spawns, one
// wandering Drifter instead. It reuses Yellow Rooms art for the MVP; a real
// settlement biome would get its own tile set.
var SafeHouse = Def{
	Name: "Safehouse",
	Kind: KindSettlement,

	DungeonCfg: dungeon.Config{Width: 40, Height: 24, MaxRooms: 8, MinRoomSize: 5, MaxRoomSize: 9},

	Tiles: YellowRooms.Tiles,

	Monsters:     []SpawnEntry{{MonsterKind: actor.KindDrifter, Weight: 1}},
	MonsterCount: [2]int{1, 1},

	Items:     nil,
	ItemCount: [2]int{0, 0},
}

// ForDepth maps a dungeon depth to the biome generated there.
var ForDepth = map[int]Def{
	1: YellowRooms,
	2: SafeHouse,
}

// Pick returns the biome for depth, falling back to YellowRooms for any
// depth without an explicit entry so descent never runs out of floors.
func Pick(depth int) Def {
	if d, ok := ForDepth[depth]; ok {
		return d
	}
	return YellowRooms
}

// PickMonster chooses one monster kind from d's weighted spawn table. ok is
// false if the biome spawns no monsters.
func (d Def) PickMonster(rng *rand.Rand) (kind actor.Kind, ok bool) {
	total := 0
	for _, e := range d.Monsters {
		total += e.Weight
	}
	if total <= 0 {
		return 0, false
	}
	roll := rng.IntN(total)
	for _, e := range d.Monsters {
		if roll < e.Weight {
			return e.MonsterKind, true
		}
		roll -= e.Weight
	}
	return 0, false
}

// PickItem chooses one item ID from d's weighted floor spawn table. ok is
// false if the biome spawns no items.
func (d Def) PickItem(rng *rand.Rand) (id item.ID, ok bool) {
	total := 0
	for _, e := range d.Items {
		total += e.Weight
	}
	if total <= 0 {
		return 0, false
	}
	roll := rng.IntN(total)
	for _, e := range d.Items {
		if roll < e.Weight {
			return e.ItemID, true
		}
		roll -= e.Weight
	}
	return 0, false
}
