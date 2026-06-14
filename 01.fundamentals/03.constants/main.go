package main

import "fmt"


func main() {


	const pi float64 = 3.15
	fmt.Println(pi)

	const pi2 = 3.1543
	fmt.Println(pi2)

	const (
		a = 1
		b = 2
		c = 3
	)

	fmt.Println(a, b, c)

	const (
		sunday = iota
		monday
		tuesday
		wednesday
	)
	fmt.Println(sunday, monday, tuesday, wednesday)
}