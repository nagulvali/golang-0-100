// Challenge 02: Create a program that stores a temperature value and prints it with a label.
// convert deg -> fah and fah -> deg

package main

import "fmt"


func scaleConverter(inputScale string, inputTemp int) (float32, string) {
	var outputTemp float32
	var outputScale string

	if inputScale == "deg" {
		outputTemp = (float32(inputTemp) * 1.8) + 32
		outputScale = "fah"
	} else {
		outputTemp = float32((inputTemp - 32))/1.8
		outputScale = "deg"
	}

	return outputTemp, outputScale
}

func main() {

	fmt.Println("temp scale converter from deg to fah and vis-a-vis")
	var scale string
	var inputTemp int
	
	fmt.Printf("Enter temp scale(deg/fah) of the number: ")
	fmt.Scan(&scale)
	fmt.Printf("Enter temp in %s: ", scale)
	fmt.Scan(&inputTemp)

	outputTemp, outputScale := scaleConverter(scale, inputTemp)


	fmt.Printf("Converted temp scale from %s to %s:\n", scale, outputScale)
	fmt.Printf("The converted temp is %v %s", outputTemp, outputScale)

}



