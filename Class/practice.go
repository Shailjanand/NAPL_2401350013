package main

import "fmt"

// Function that modifies original variable using pointer
func changeValue(x *int) {

	fmt.Println("Before change:", *x)

	*x = 100

	fmt.Println("After change:", *x)
}

// Structure
type Student struct {
	name string
	age  int
}

// Function that modifies Student values using pointer
func changeStudent(s *Student) {
	s.name = "Rahul"
	s.age = 25
}

func main() {

	// (1) Pointer declaration, address and dereferencing
	x := 50

	fmt.Println("Value of x:", x)
	fmt.Println("Address of x:", &x)
	fmt.Println("Value using pointer:", *(&x))

	// Create pointer
	p := &x

	fmt.Println("Pointer p stores:", p)
	fmt.Println("Value using *p:", *p)

	// (2) Pass pointer to function
	fmt.Println("\nBefore function call, x =", x)

	changeValue(p)

	fmt.Println("After function call, x =", x)

	// (3) Allocate structure using new()
	s := new(Student)

	// Initial values
	s.name = "Shailja"
	s.age = 21

	fmt.Println("\nBefore changing Student:")
	fmt.Println("Name:", s.name)
	fmt.Println("Age:", s.age)

	// Pass structure pointer to function
	changeStudent(s)

	fmt.Println("\nAfter changing Student:")
	fmt.Println("Name:", s.name)
	fmt.Println("Age:", s.age)
}
