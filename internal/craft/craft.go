// Package craft turns held item components into new items via a small,
// data-driven recipe table.
package craft

import "ebe-boilerplate/internal/item"

// RecipeID names one recipe.
type RecipeID int

const (
	RecipeFlare RecipeID = iota
)

// Recipe is one craftable transformation: consume Inputs, produce Output.
type Recipe struct {
	ID        RecipeID
	Name      string
	Inputs    []item.Stack
	Output    item.ID
	OutputQty int
}

// Recipes is the table of every recipe in the game.
var Recipes = []Recipe{
	{
		ID:   RecipeFlare,
		Name: "Noisemaker Flare",
		Inputs: []item.Stack{
			{ID: item.Rag, Count: 1},
			{ID: item.Bottle, Count: 1},
		},
		Output:    item.Flare,
		OutputQty: 1,
	},
}

// Available returns every recipe whose inputs inv currently satisfies.
func Available(inv *item.Inventory) []Recipe {
	var out []Recipe
	for _, r := range Recipes {
		if canAfford(inv, r) {
			out = append(out, r)
		}
	}
	return out
}

// Craft consumes r's inputs from inv and adds its output, reporting false
// and leaving inv unchanged if the inputs aren't fully held.
func Craft(inv *item.Inventory, r Recipe) bool {
	if !canAfford(inv, r) {
		return false
	}
	for _, in := range r.Inputs {
		inv.Remove(in.ID, in.Count)
	}
	inv.Add(r.Output, r.OutputQty)
	return true
}

func canAfford(inv *item.Inventory, r Recipe) bool {
	for _, in := range r.Inputs {
		if inv.Count(in.ID) < in.Count {
			return false
		}
	}
	return true
}
