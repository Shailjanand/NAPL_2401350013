package main

import "fmt"

type Students struct {
	Name  string
	Age   int
	marks float64
}

func main() {
	//create slices
	Class := []Students{
		{"shailjanand", 20, 100},
		{"tarun", 50, 100},
	}
	for _, Class := range Class {
		fmt.Println(Class.Name, Class.marks)
	}

}
