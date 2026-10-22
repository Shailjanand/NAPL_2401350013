package main

import "fmt"

func square(ch chan string) {
	fmt.Println("Square goroutine started")
	n := 6
	ch <- fmt.Sprintf("Square of %d = %d", n, n*n)
	fmt.Println("Square goroutine completed")
}

func cube(ch chan string) {
	fmt.Println("Cube goroutine started")
	n := 3
	ch <- fmt.Sprintf("Cube of %d = %d", n, n*n*n)
	fmt.Println("Cube goroutine completed")
}

func fibonacci(ch chan string) {
	fmt.Println("Fibonacci goroutine started")

	a, b := 0, 1
	result := ""
	for i := 0; i < 7; i++ {
		result += fmt.Sprintf("%d ", a)
		a, b = b, a+b
	}

	ch <- "Fibonacci series: " + result
	fmt.Println("Fibonacci goroutine completed")
}

func main() {
	ch := make(chan string)

	go square(ch)
	go cube(ch)
	go fibonacci(ch)

	for i := 0; i < 3; i++ {
		fmt.Println(<-ch)
	}

}
