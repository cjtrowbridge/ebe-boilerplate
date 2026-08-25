// Package trick defines the verbs the player can use on an entity instead of
// fighting it, and the pure function that resolves one attempt against a
// target's declared vulnerabilities. It intentionally knows nothing about
// actors, items, or AI so that packages higher up the dependency graph can
// depend on it without any import cycle.
package trick

import (
	"fmt"
	"math/rand/v2"
)

// baseChance and perSkill turn a governing attribute score (Moxie for
// Intimidate, Huzpah for Distract) into a percent chance of success against
// a target that is actually vulnerable to the verb — a target with no
// vulnerability to it always backfires regardless of skill.
const (
	baseChance = 40
	perSkill   = 6
	minChance  = 5
	maxChance  = 95
)

// Verb is a player action aimed at an entity instead of a weapon.
type Verb int

const (
	// Distract lures an entity's attention away, typically with a thrown or
	// noise-making item.
	Distract Verb = iota
	// Intimidate confronts an entity directly with a stance or action that
	// costs no item.
	Intimidate
)

func (v Verb) String() string {
	switch v {
	case Distract:
		return "distract"
	case Intimidate:
		return "intimidate"
	default:
		return "unknown"
	}
}

// EffectKind is what a successful trick does to its target.
type EffectKind int

const (
	// EffectNone means the verb has no defined effect on this target: the
	// attempt backfires.
	EffectNone EffectKind = iota
	// EffectFlee sends the target away from the player for Duration turns.
	EffectFlee
	// EffectFreeze skips the target's turns entirely for Duration turns.
	EffectFreeze
	// EffectPassive makes the target ignore the player for Duration turns
	// without actively fleeing.
	EffectPassive
)

// Effect is what a target does in response to a verb it is vulnerable to.
type Effect struct {
	Kind     EffectKind
	Duration int
}

// Outcome is the result of one Resolve call, ready to apply to AI state and
// report to the player.
type Outcome struct {
	Success bool
	Effect  Effect
	Message string
}

// Resolve looks verb up in vulnerabilities, owned by the caller (an entity's
// definition), and reports what happens. A verb absent from the map, or
// present but mapped to EffectNone, is an unwinnable backfire regardless of
// skill: Success is false and the caller should treat the target as newly
// hostile. Otherwise skill (the player's Moxie for Intimidate, Huzpah for
// Distract) is rolled against a percent chance via rng: even a vulnerable
// target can shrug off a badly-played attempt.
func Resolve(vulnerabilities map[Verb]Effect, verb Verb, targetName string, skill int, rng *rand.Rand) Outcome {
	eff, ok := vulnerabilities[verb]
	if !ok || eff.Kind == EffectNone {
		return Outcome{
			Success: false,
			Message: fmt.Sprintf("The %s isn't fooled — it turns on you!", targetName),
		}
	}

	if rng.IntN(100) >= Chance(skill) {
		return Outcome{
			Success: false,
			Message: fmt.Sprintf("You fumble it — the %s catches on and turns on you!", targetName),
		}
	}

	var msg string
	switch eff.Kind {
	case EffectFlee:
		msg = fmt.Sprintf("The %s flees!", targetName)
	case EffectFreeze:
		msg = fmt.Sprintf("The %s freezes in place!", targetName)
	case EffectPassive:
		msg = fmt.Sprintf("The %s loses interest in you.", targetName)
	}

	return Outcome{Success: true, Effect: eff, Message: msg}
}

// Chance converts a skill score into a clamped percent success chance
// against a target actually vulnerable to the verb. Exported so the UI can
// display it on the character sheet without duplicating the formula.
func Chance(skill int) int {
	c := baseChance + skill*perSkill
	if c < minChance {
		return minChance
	}
	if c > maxChance {
		return maxChance
	}
	return c
}
