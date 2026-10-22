package main

import (
	"fmt"
	"slices"
)

func main() {

	students := []string{"Shailjanand", "Tarun", "Badal"} // create slice
	fmt.Println("original slice", students)

	students = append(students, "aryan") //adding
	fmt.Println("after adding", students)

	students[2] = "vansh" //update
	fmt.Println("after update", students)

	slices.Delete(students, 1, 2) // delete
	fmt.Println("after delete", students)

	marks := map[string]int{
		"Math":     85,
		"Science":  90,
		"English":  78,
		"Computer": 95,
	}

	fmt.Println("\nInitial Map:", marks)

	marks["Hindi"] = 88
	fmt.Println("After Inserting Hindi:", marks)

	var subject string

	fmt.Print("Enter subject to delete: ")
	fmt.Scan(&subject)

	delete(marks, subject)

	fmt.Println("After Deleting", subject, ":", marks)

	fmt.Print("Enter subject to lookup: ")
	fmt.Scan(&subject)

	fmt.Println("Marks:", marks[subject])

}
