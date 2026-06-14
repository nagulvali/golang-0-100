package main

import "fmt"


func main() {
	var any interface{} = 123
	str := any.(string)
	fmt.Println(str)
}