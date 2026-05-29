package interactions

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func GetPlayerChoice(specialAttackIsAvailable bool) string {
	for {
		userInput, _ := GetPlayerInput()

		if userInput == "1" {
			return "ATTACK"
		} else if userInput == "2" {
			return "HEAL"
		} else if userInput == "3" && specialAttackIsAvailable {
			return "SPECIAL_ATTACK"
		}

		fmt.Println("Wrong Input!, try Again...")
	}
}

func GetPlayerInput() (string, error) {
	fmt.Print("Your Choice: ")
	userInput, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	userInput = strings.Replace(userInput, "\n", "", -1)
	return userInput, nil
}
