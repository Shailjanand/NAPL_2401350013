package main

import "fmt"

// func main() {
// 	var a, b int

// 	fmt.Print("Enter first number: ")
// 	fmt.Scan(&a)

// 	fmt.Print("Enter second number: ")
// 	fmt.Scan(&b)

// 	fmt.Println("Addition:", a+b)
// 	fmt.Println("Subtraction:", a-b)
// 	fmt.Println("Multiplication:", a*b)
// }

// func sum(nums ...int) int {
// 	total := 0

// 	for _, n := range nums {
// 		total += n
// 	}

// return total
// }
// type celsius float64

// func (c celsius) TOF() float64 {
// 	return float64(c)*1.8 + 32
// }

func result(a, b, c int) (float64, bool) {
	avg := float64(a+b+c) / 3
	return avg, avg >= 40
}
func main() {
	a := 100
	b := 200
	c := 100
	fmt.Println(result(a, b, c))
}
