// Package combat resolves a bump-attack between two actors.
package combat

import (
	"math/rand/v2"

	"ebe-boilerplate/internal/actor"
)

// Result reports what one attack did.
type Result struct {
	Damage   int
	Defeated bool
}

// Resolve applies attacker's attack to defender, mutating defender's HP
// directly, and reports the outcome. Damage is attack minus defense plus a
// small amount of variance, floored at 1 so every hit does something.
// Attack is attacker.EffectiveAttack(), which accounts for an equipped
// weapon (and the attribute it scales off) instead of the flat base stat.
func Resolve(attacker, defender *actor.Actor, rng *rand.Rand) Result {
	dmg := attacker.EffectiveAttack() - defender.Stats.Defense + rng.IntN(3) - 1
	if dmg < 1 {
		dmg = 1
	}

	defender.Stats.HP -= dmg
	if defender.Stats.HP <= 0 {
		defender.Stats.HP = 0
		defender.Dead = true
	}

	return Result{Damage: dmg, Defeated: defender.Dead}
}
