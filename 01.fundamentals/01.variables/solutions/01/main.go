// Challenge 01: Declare three variables for name, age, and city, then print them in one sentence.

package main

import "fmt"

// variable at the package level scope can not be declared with short hand method like name := "nagulvali"
// Note: no need to remember it as golang lint will give red line with "expected declaration" error

var name string = "Nagul Vali"

// for every execute go program (if you want to execute the program from cli like `go run main.go`` or build go program for cli)
// it should have a main package with one single main function
// main function is the entry point for execution
func main() {

	age := 32
	city := "Hyderabad"

	fmt.Println("Name: ", name)
	fmt.Println("Age: ", age)
	fmt.Printf("City: %v\n", city)

}


