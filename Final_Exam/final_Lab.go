package main

import "fmt"

func main() {
	var a, b float64
	var operator string
	var n int

	fmt.Print("Enter two numbers: ")
	fmt.Scan(&a, &b)

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&operator)

	switch operator {
	case "+":
		fmt.Printf("Result = %.2f\n", a+b)

	case "-":
		fmt.Printf("Result = %.2f\n", a-b)

	case "*":
		fmt.Printf("Result = %.2f\n", a*b)

	case "/":
		fmt.Printf("Result = %.2f\n", a*b)

	default:
		fmt.Println("Invalid operator")
	}

	fmt.Print("Enter an integer: ")
	fmt.Scan(&n)

	fmt.Println("Multiplication Table:")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", n, i, n*i)
	}

	if n%2 == 0 {
		fmt.Println(n, "is Even")
	} else {
		fmt.Println(n, "is Odd")
	}

}
