package main

import (
	"github.com/adelbbj/monsterslayer/interactions"
)

func main() {
	startGame()

	winner := "" // Player || Monster || ""

	for winner == "" {
		winner = executeRound()
	}

	endGame()
}

func startGame() {
	interactions.PrintGreeting()
}

func executeRound() string {
	// Implementation for executing a round
	return "" // Return the winner of the round
}

func endGame() {}
