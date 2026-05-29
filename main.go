package main

import (
	"github.com/adelbbj/monsterslayer/actions"
	"github.com/adelbbj/monsterslayer/interactions"
)

var currentRound = 0
var gameRoundsData = []interactions.RoundData{}

func main() {
	startGame()

	winner := "" // Player || Monster || ""

	for winner == "" {
		winner = executeRound()
	}

	endGame(winner)
}

func startGame() {
	interactions.PrintGreeting()
}

func executeRound() string {
	currentRound++
	isSpecialRound := currentRound%3 == 0

	interactions.ShowAvailableActions(isSpecialRound)
	userChoice := interactions.GetPlayerChoice(isSpecialRound)

	var playerAttackDamage int
	var playerHealValue int
	var monsterAttackDamage int

	if userChoice == "ATTACK" {
		playerAttackDamage = actions.AttackMonster(false)
	} else if userChoice == "HEAL" {
		playerHealValue = actions.HealPlayer()
	} else {
		playerAttackDamage = actions.AttackMonster(true)
	}

	monsterAttackDamage = actions.AttackPlayer()

	monsterHealth, playerHealth := actions.GetHealthAmounts()

	roundData := interactions.RoundData{
		Action:              userChoice,
		PlayerAttackDamage:  playerAttackDamage,
		PlayerHealValue:     playerHealValue,
		MonsterAttackDamage: monsterAttackDamage,
		PlayerHealth:        playerHealth,
		MonsterHealth:       monsterHealth,
	}

	gameRoundsData = append(gameRoundsData, roundData)

	interactions.PrintRoundStatistics(&roundData)

	if playerHealth <= 0 {
		return "Monster Wins!"
	} else if monsterHealth <= 0 {
		return "Player Wins!"
	}

	return ""
}

func endGame(winner string) {
	interactions.DeclareWinner(winner)
	interactions.WriteLogFile(&gameRoundsData)
}
