package actions

import (
	"math/rand"
	"time"
)

var randSource = rand.NewSource(time.Now().UnixNano())
var randGenerator = rand.New(randSource)

var currentMonsterHealth = MONSTER_HEALTH
var currentPlayerHealth = PLAYER_HEALTH

func AttackMonster(isSpecialAttack bool) int {
	minAttackValue := PLAYER_ATTACK_MIN_DAMAGE
	maxAttackValue := PLAYER_ATTACK_MAX_DAMAGE

	if isSpecialAttack {
		minAttackValue = PLAYER_SPECIAL_ATTACK_MIN_DAMAGE
		maxAttackValue = PLAYER_SPECIAL_ATTACK_MAX_DAMAGE
	}

	dmgValue := generateRandBetween(minAttackValue, maxAttackValue)
	currentMonsterHealth -= dmgValue

	return dmgValue
}

func HealPlayer() int {
	minHealValue := PLAYER_HEAL_MIN
	maxHealValue := PLAYER_HEAL_MAX

	healValue := generateRandBetween(minHealValue, maxHealValue)
	healthDiff := PLAYER_HEALTH - currentPlayerHealth

	if healthDiff >= healValue {
		currentPlayerHealth += healValue
		return healValue
	} else {
		currentPlayerHealth = PLAYER_HEALTH
		return healthDiff
	}

}

func AttackPlayer() int {
	minAttackValue := MONSTER_ATTACK_MIN_DAMAGE
	maxAttackValue := MONSTER_ATTACK_MAX_DAMAGE

	dmgValue := generateRandBetween(minAttackValue, maxAttackValue)
	currentPlayerHealth -= dmgValue

	return dmgValue
}

func GetHealthAmounts() (int, int) {
	return currentMonsterHealth, currentPlayerHealth

}

func generateRandBetween(min int, max int) int {
	return randGenerator.Intn(max-min) + min
}
