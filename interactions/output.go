package interactions

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/common-nighthawk/go-figure"
)

type RoundData struct {
	Action              string
	PlayerAttackDamage  int
	PlayerHealValue     int
	MonsterAttackDamage int
	PlayerHealth        int
	MonsterHealth       int
}

func PrintGreeting() {
	figure.NewFigure("Monster Slayer", "", true).Print()
	fmt.Println("Welcome to Monster Slayer!")
	fmt.Println("Starting game...")
}

func ShowAvailableActions(specialAttackIsAvailable bool) {
	fmt.Println("Choose Your Actions:")
	fmt.Println("========================================")
	fmt.Println("(1) Attack Monster")
	fmt.Println("(2) Heal")

	if specialAttackIsAvailable {
		fmt.Println("(3) Special Attack")

	}
}

func DeclareWinner(winner string) {
	fmt.Println("---------------------------")
	gameOverFigure := figure.NewFigure("Game Over", "", true)
	gameOverFigure.Print()
	fmt.Println("---------------------------")
	fmt.Printf("%v Won!\n", winner)
}

func PrintRoundStatistics(data *RoundData) {
	if data.Action == "ATTACK" {
		fmt.Printf("Player Attacked to Monster for %v damage.\n", data.PlayerAttackDamage)
	} else if data.Action == "SPECIAL_ATTACK" {
		fmt.Printf("Player Performed Special Attack on Monster for %v damage.\n", data.PlayerAttackDamage)
	} else {
		fmt.Printf("Player Healed for %v.\n", data.PlayerHealValue)
	}

	fmt.Printf("Monster Attacked Player for %v damage.\n", data.MonsterAttackDamage)
	fmt.Printf("Player Health: %v.\n", data.PlayerHealth)
	fmt.Printf("Monster Health: %v.\n", data.MonsterHealth)
}

func WriteLogFile(rounds *[]RoundData) {
	executablePath, err := os.Executable()

	if err != nil {
		fmt.Println("Writing Log Failed!")
		return
	}

	executablePath = filepath.Dir(executablePath)

	file, err := os.Create(executablePath + "game-log.txt")
	// file, err := os.Create("game-log.txt")

	if err != nil {
		fmt.Println("Saving logs failed! exiting...")
		return
	}

	for idx, value := range *rounds {
		logEntry := map[string]string{
			"Round":                 fmt.Sprint(idx + 1),
			"Action":                value.Action,
			"Player Attack Damage":  fmt.Sprint(value.PlayerAttackDamage),
			"Player Heal Value":     fmt.Sprint(value.PlayerHealValue),
			"Monster Attack Damage": fmt.Sprint(value.MonsterAttackDamage),
			"Player Health":         fmt.Sprint(value.PlayerHealth),
		}

		logLine := fmt.Sprintln(logEntry)

		_, err = file.WriteString(logLine)

		if err != nil {
			fmt.Println("Writing into log file failed! exiting...")
			continue
		}
	}

	file.Close()
	fmt.Println("Wrote Data to log!")
}
