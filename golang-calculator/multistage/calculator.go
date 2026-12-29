package main

import (
	"errors"
	"fmt"
)

func calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
                return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, errors.New("cannot divide by zero")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("invalid operator: %s", op)
	}
}

func main() {
	var num1, num2 float64
	var operator string

	fmt.Println("=== Go CLI Calculator ===")
	fmt.Print("Enter first number: ")
	if _, err := fmt.Scan(&num1); err != nil {
		fmt.Println("Invalid number input.")
		return
	}

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&operator)

	fmt.Print("Enter second number: ")
	if _, err := fmt.Scan(&num2); err != nil {
		fmt.Println("Invalid number input.")
		return
	}

	result, err := calculate(num1, num2, operator)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
fmt.Printf("Result: %.2f %s %.2f = %.2f\n", num1, operator, num2, result)
}

