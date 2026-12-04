package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	var a, b int64
	var x, y float64

	for {
		fmt.Print("Enter first integer: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.ParseInt(input, 10, 64)

		if err == nil && num >= -1000000000 && num <= 1000000000 {
			a = num
			break
		}

		fmt.Println("Invalid input! Enter a valid integer.")
	}

	for {
		fmt.Print("Enter second integer: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.ParseInt(input, 10, 64)

		if err == nil && num >= -1000000000 && num <= 1000000000 {
			b = num
			break
		}

		fmt.Println("Invalid input! Enter a valid integer.")
	}

	fmt.Println("\nInteger Operations:")
	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)

	for {
		fmt.Print("\nEnter first float: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.ParseFloat(input, 64)

		if err == nil && num >= -1000000000 && num <= 1000000000 {
			x = num
			break
		}

		fmt.Println("Invalid input! Enter a valid float.")
	}

	for {
		fmt.Print("Enter second float: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.ParseFloat(input, 64)

		if err == nil && num >= -1000000000 && num <= 1000000000 {
			y = num
			break
		}

		fmt.Println("Invalid input! Enter a valid float.")
	}

	fmt.Println("\nFloat Operations:")
	fmt.Println("Addition:", x+y)
	fmt.Println("Subtraction:", x-y)
	fmt.Println("Multiplication:", x*y)
}
