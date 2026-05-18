package main

import "fmt"


func main() {
	var s string
	var i int
	var b bool

	fmt.Println(s, i , b)

	// group/multi declaration

	var x,y,z = 1, 2, 3

	var (
		host = "localhost"
		port = 8080
		debug = true
	)

	fmt.Println(x, y, z)
	fmt.Println(host, port, debug)
}