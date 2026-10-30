package main

import "fmt"

func changeValue(a *int) {
	*a = 100
}

type Students struct {
	name string
	age  int
}

func changeStudent(s *Students) {
	fmt.Println("enter your name")
	fmt.Scan(&s.name)

	fmt.Println("enter your Age")
	fmt.Scan(&s.age)
	// s.name = "Shailja nand"
	// s.age = 20
}

func main() {

	// part 1
	x := 50

	fmt.Println("value of x:", x)
	fmt.Println("address of x:", &x)
	p := &x
	fmt.Println("value using pointer:", *p)

	// part 2
	fmt.Println("Value of  variable before modification:", x)
	changeValue(&x)
	fmt.Println("Value of  variable after modification:", x)

	//Part 3
	s := new(Students)

	fmt.Println("Structure fields before modfication")
	fmt.Println("Name:", s.name)
	fmt.Println("Age:", s.age)

	changeStudent(s)

	fmt.Println("Structure fields after modfication")
	fmt.Println("Name:", s.name)
	fmt.Println("Age:", s.age)

}
