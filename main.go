package main

import (
	"fmt"
	"strconv"
)

func main() {

	blue := "\033[34m"
	red := "\033[31m"
	green := "\033[32m"
	reset := "\033[0m"
	for {
	start:
		var inputWeight string
		var action string

		fmt.Println(blue + "[1]: kg to g" + reset)
		fmt.Println(blue + "[2]: g to kg" + reset)
		fmt.Println(blue + "Enter weight" + reset)
		fmt.Scan(&inputWeight)
		if inputWeight == "quit" {
			fmt.Println(green + "Thank you for using our site, we hope to see you again!" + reset)
			break

		}

		convertWeight, err := strconv.ParseFloat(inputWeight, 64)
		if err != nil {
			fmt.Println(red + "not a valid number" + reset)
			goto start
		}

		fmt.Println(blue + "input action" + reset)
		fmt.Scan(&action)
		if action == "quit" {
			fmt.Println(green + "Thank you for using this site, we hope to see you again" + reset)
			break

		}
		if action != "1" && action != "2" {
			fmt.Println(red + "not a valid action" + reset)
			goto start
		}

		switch action {
		case "1":
			Output := convertWeight * 1000
			fmt.Println(Output, "g")
		case "2":
			Output := convertWeight / 1000
			fmt.Println(Output, "kg")
		}

	}

}
