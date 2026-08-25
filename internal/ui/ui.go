// Package ui draws the HUD strip and the inventory/crafting modal panels
// over the rendered level.
package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"

	"ebe-boilerplate/internal/actor"
	"ebe-boilerplate/internal/craft"
	"ebe-boilerplate/internal/game"
	"ebe-boilerplate/internal/item"
	"ebe-boilerplate/internal/trick"
)

var (
	face        = basicfont.Face7x13
	colText     = color.White
	colDim      = color.RGBA{R: 0xAA, G: 0xAA, B: 0xAA, A: 0xFF}
	colHPFill   = color.RGBA{R: 0xC4, G: 0x3D, B: 0x3D, A: 0xFF}
	colHPBack   = color.RGBA{R: 0x3A, G: 0x1A, B: 0x1A, A: 0xFF}
	colPanelBG  = color.RGBA{R: 0x10, G: 0x10, B: 0x18, A: 0xE0}
	colPanelEdg = color.RGBA{R: 0xE8, G: 0xD9, B: 0x7A, A: 0xFF}
	colCursor   = color.RGBA{R: 0xE8, G: 0x62, B: 0x2B, A: 0xFF}
)

const lineHeight = 16

// Draw renders the bottom HUD strip: HP bar, depth, and the recent message
// log, starting at hudY.
func Draw(screen *ebiten.Image, st *game.State, hudY int) {
	p := st.Player
	w := float32(screen.Bounds().Dx())

	vector.FillRect(screen, 0, float32(hudY), w, float32(screen.Bounds().Dy()-hudY), color.Black, false)

	barW := float32(200)
	vector.FillRect(screen, 10, float32(hudY+10), barW, 14, colHPBack, false)
	if p.Stats.MaxHP > 0 {
		frac := float32(p.Stats.HP) / float32(p.Stats.MaxHP)
		vector.FillRect(screen, 10, float32(hudY+10), barW*frac, 14, colHPFill, false)
	}
	text.Draw(screen, fmt.Sprintf("%s  HP %d/%d", p.Name, p.Stats.HP, p.Stats.MaxHP), face, 14, hudY+21, colText)
	text.Draw(screen, fmt.Sprintf("Depth %d", st.Depth), face, 230, hudY+21, colText)

	if st.Mode == game.ModeGameOver {
		text.Draw(screen, "YOU DIED", face, 340, hudY+21, colHPFill)
	}

	if st.Mode == game.ModeLook {
		text.Draw(screen, "Look: "+st.LookText, face, 340, hudY+21, colPanelEdg)
	}

	text.Draw(screen, "? for hotkeys", face, int(w)-120, hudY+21, colDim)

	for i, msg := range st.Log {
		text.Draw(screen, msg, face, 10, hudY+40+i*lineHeight, colDim)
	}
}

// DrawCharacterCreation renders the pre-game name-and-class picker.
func DrawCharacterCreation(screen *ebiten.Image, st *game.State) {
	screen.Fill(color.RGBA{R: 0x10, G: 0x10, B: 0x18, A: 0xFF})

	text.Draw(screen, "BACKROOMS", face, 280, 60, colPanelEdg)

	nameCol := colDim
	if st.CreationFocus == 1 {
		nameCol = colCursor
	}
	text.Draw(screen, "Name (Tab to edit):", face, 60, 110, colText)
	caret := ""
	if st.CreationFocus == 1 {
		caret = "_"
	}
	text.Draw(screen, string(st.CreationName)+caret, face, 60, 130, nameCol)

	var classCol color.Color = colDim
	if st.CreationFocus == 0 {
		classCol = colText
	}
	text.Draw(screen, "Class (up/down):", face, 60, 170, classCol)
	const classStep = lineHeight * 2
	for i, c := range actor.Classes {
		y := 170 + (i+1)*classStep
		var col color.Color = colText
		prefix := "  "
		if st.CreationFocus == 0 && i == st.CreationClass {
			col = colCursor
			prefix = "> "
		}
		a := c.Attributes
		line := fmt.Sprintf("%s%-10s Str%-3d Dex%-3d Con%-3d Mox%-3d Huz%-3d", prefix, c.Name, a.Strength, a.Dexterity, a.Constitution, a.Moxie, a.Huzpah)
		text.Draw(screen, line, face, 60, y, col)
		text.Draw(screen, c.Description, face, 60, y+14, colDim)
	}

	footerY := 170 + (len(actor.Classes)+1)*classStep
	text.Draw(screen, "Enter to begin", face, 60, footerY, colDim)
}

// DrawCharacterSheet renders the player's name, class, attributes, derived
// stats, skills (each tagged with the attribute and current success chance
// governing it), and known crafting recipes.
func DrawCharacterSheet(screen *ebiten.Image, st *game.State) {
	p := st.Player
	a := p.Attributes

	weaponDef := item.Defs[p.Equipped]
	weaponLine := "Weapon   Fists (melee, Strength)"
	if weaponDef.Weapon != item.NotWeapon {
		class := "melee, Strength"
		if weaponDef.Weapon == item.Ranged {
			class = fmt.Sprintf("ranged %d, Dexterity", weaponDef.Range)
		}
		weaponLine = fmt.Sprintf("Weapon   %s (%s)", weaponDef.Name, class)
	}

	lines := []string{
		fmt.Sprintf("%s the %s", p.Name, p.ClassName),
		"",
		"Attributes:",
		fmt.Sprintf("  Strength      %d", a.Strength),
		fmt.Sprintf("  Dexterity     %d", a.Dexterity),
		fmt.Sprintf("  Constitution  %d", a.Constitution),
		fmt.Sprintf("  Moxie         %d", a.Moxie),
		fmt.Sprintf("  Huzpah        %d", a.Huzpah),
		"",
		fmt.Sprintf("HP       %d/%d", p.Stats.HP, p.Stats.MaxHP),
		fmt.Sprintf("Attack   %d (effective, current weapon)", p.EffectiveAttack()),
		fmt.Sprintf("Defense  %d", p.Stats.Defense),
		weaponLine,
		fmt.Sprintf("Depth    %d", st.Depth),
		"",
		"Skills:",
		"  Melee       Bump into a hostile to strike it. (Str, or Dex with a ranged weapon)",
		"  Ranged      Fire an equipped ranged weapon at a visible foe (R).",
		fmt.Sprintf("  Distract    Lure a visible enemy within 5 tiles (T); costs a Flare. (Huzpah %d, %d%% vs. a susceptible foe)", a.Huzpah, trick.Chance(a.Huzpah)),
		fmt.Sprintf("  Intimidate  Stand down an adjacent enemy (F); no item cost. (Moxie %d, %d%% vs. a susceptible foe)", a.Moxie, trick.Chance(a.Moxie)),
	}

	lines = append(lines, "", "Known recipes:")
	for _, r := range craft.Recipes {
		lines = append(lines, "  "+r.Name+"  ("+recipeIngredients(r)+")")
	}

	drawPanel(screen, "Character", lines, -1)
}

func recipeIngredients(r craft.Recipe) string {
	s := ""
	for i, in := range r.Inputs {
		if i > 0 {
			s += " + "
		}
		s += fmt.Sprintf("%s x%d", item.Defs[in.ID].Name, in.Count)
	}
	return s
}

// DrawInventory renders a modal listing the player's held item stacks.
// Confirm on a weapon equips or unequips it; the panel marks whichever one
// is currently worn.
func DrawInventory(screen *ebiten.Image, st *game.State) {
	lines := make([]string, 0, len(st.Player.Inventory.Stacks))
	for _, stack := range st.Player.Inventory.Stacks {
		def := item.Defs[stack.ID]
		line := fmt.Sprintf("%s x%d", def.Name, stack.Count)
		if def.Weapon != item.NotWeapon {
			if st.Player.Equipped == stack.ID {
				line += " [equipped]"
			} else {
				line += " (Enter to equip)"
			}
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = []string{"(empty)"}
	}
	drawPanel(screen, "Inventory", lines, st.Cursor)
}

// DrawCrafting renders a modal listing recipes the player can currently
// afford, selectable to craft with Confirm.
func DrawCrafting(screen *ebiten.Image, st *game.State) {
	recipes := craft.Available(st.Player.Inventory)
	lines := make([]string, 0, len(recipes))
	for _, r := range recipes {
		lines = append(lines, r.Name)
	}
	if len(lines) == 0 {
		lines = []string{"(no recipes available)"}
	}
	drawPanel(screen, "Craft", lines, st.Cursor)
}

// hotkeys is the hotkeys reference shown by DrawHelp, grouped for
// readability. Keep this in sync with the bindings in internal/input.
var hotkeys = []string{
	"Move / attack   Arrows, hjkl+yubn, numpad",
	"Wait            . or 5",
	"Pick up         G",
	"Descend stairs  ,",
	"Distract        T  (nearby, uses a Flare)",
	"Intimidate      F  (adjacent)",
	"Ranged attack   R  (needs a ranged weapon equipped)",
	"Look            X  (move cursor, X/Esc to exit)",
	"Inventory       I  (Enter to equip/unequip a weapon)",
	"Crafting        C  (Enter to craft selection)",
	"Character sheet V",
	"Hotkeys         ?",
}

// DrawHelp renders the hotkeys reference panel.
func DrawHelp(screen *ebiten.Image) {
	drawPanel(screen, "Hotkeys", hotkeys, -1)
}

func drawPanel(screen *ebiten.Image, title string, lines []string, cursor int) {
	x, y := float32(60), float32(40)

	maxLen := len(title)
	for _, l := range lines {
		if len(l) > maxLen {
			maxLen = len(l)
		}
	}
	w := float32(40 + maxLen*7)
	if w < 280 {
		w = 280
	}
	h := float32(24 + len(lines)*lineHeight + 12)

	vector.FillRect(screen, x, y, w, h, colPanelBG, false)
	vector.StrokeRect(screen, x, y, w, h, 1, colPanelEdg, false)
	text.Draw(screen, title, face, int(x)+10, int(y)+20, colPanelEdg)

	for i, line := range lines {
		ly := int(y) + 20 + (i+1)*lineHeight
		var c color.Color = colText
		if i == cursor {
			c = colCursor
			text.Draw(screen, ">", face, int(x)+6, ly, c)
		}
		text.Draw(screen, line, face, int(x)+20, ly, c)
	}
}
