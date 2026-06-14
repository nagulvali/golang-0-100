package main

import (
	"fmt"
)


func main() {

	// data types
	// Basic Types:
	// - Numeric types
	a := 1 // decimal
	b := 1.2 // floating
	c := complex(3, 4)

	fmt.Println(a, b, c)
	fmt.Printf("%T, %T, %T\n", a, b, c)

	// - bools
	fmt.Println(true, false)

	// strings
	/*
		Characters
			↓
		Unicode Code Points (runes)
			↓
		UTF-8 Encoding
			↓
		Bytes
			↓
		Stored in Memory
	*/ 
	name := "my name $ 😀 😀"
	fmt.Println(name)
	fmt.Printf("%T\n", name)
	
	fmt.Println(len(name))
	fmt.Println([]byte(name))
	fmt.Println([]rune(name))
	fmt.Println(len([]rune(name)))


	fmt.Printf("%b\n", name[len(name)-1])
}