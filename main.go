package main

import (
	"fmt"
	"strconv"
)

func main() {
	for {
	start:
		var inputWeight string
		var action string

		fmt.Println("[1]: kg to g")
		fmt.Println("[2]: g to kg")
		fmt.Println("Enter weight")
		fmt.Scan(&inputWeight)
		if inputWeight == "quit" {
			fmt.Println("Thank you for using our site, we hope to see you again!")
			break

		}

		convertWeight, err := strconv.ParseFloat(inputWeight, 64)
		if err != nil {
			fmt.Println("not a valid number")
			goto start
		}

		fmt.Println("input action")
		fmt.Scan(&action)
		if action == "quit" {
			fmt.Println("Thank you for using this site, we hope to see you again")
			break

		}
		if action != "1" && action != "2" {
			fmt.Println("not a valid action")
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
