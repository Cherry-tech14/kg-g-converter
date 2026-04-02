package main

import (
	"fmt"
)

func main() {
	fmt.Println("welcome to my simple CLI calculator!")

	var action int
	result := 0.0
	var num1, num2 float64

	for true {
		fmt.Println("\n1. Addition\n2. Subtraction\n3. Multiplication\n4 Division\n5. Exit")
		fmt.Println("select an action: ")

		if _, err := fmt.Scanln(&action); err != nil {
			fmt.Println("Invalid option")
			continue
		}

		if action <= 0 || action > 5 {
			fmt.Println("Invalid option")
			continue
		}

		if action == 5 {
			break
		}

		fmt.Println("Enter the first number: ")
		if _, err := fmt.Scanln(&num1); err != nil {
			fmt.Println("Invalid num1! ")
			continue
		}

		fmt.Println("Enter the second number: ")
		if _, err := fmt.Scanln(&num2); err != nil {
			fmt.Println("Invalid num2! ")
			continue
		}

		if action == 4 && num2 == 0 {
			fmt.Println("Cannot divide by zero! ")
			continue
		}

		switch action {
		case 1:
			result = num1 + num2
			fmt.Printf("%g + %g = %g", num1, num2, result)
		case 2:
			result = num1 - num2
			fmt.Printf("%g - %g = %g", num1, num2, result)
		case 3:
			result = num1 * num2
			fmt.Printf("%g * %g = %g", num1, num2, result)
		case 4:
			result = num1 / num2
			fmt.Printf("%g / %g = %g", num1, num2, result)
		}
	}

	fmt.Println("Take care...")
}
