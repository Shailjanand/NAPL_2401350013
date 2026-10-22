package main

import (
	"fmt"
	"math"
)

func CalculateSqrt(n float64) (float64, error) {
	if n < 0 {
		return 0, fmt.Errorf("negative input: cannot calculate square root of %f", n)
	}
	return math.Sqrt(n), nil
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero is not allowed")
	}
	return a / b, nil
}

func ValidateInput(input string) error {
	if input == "" {
		return fmt.Errorf("empty input is not allowed")
	}
	return nil
}

func main() {

	result, err := CalculateSqrt(25)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Square root:", result)
	}

	result, err = Divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Division result:", result)
	}

	result, err = CalculateSqrt(-9)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Square root:", result)
	}

	err = ValidateInput("")
	if err != nil {
		fmt.Println("Error:", err)
	}
}
