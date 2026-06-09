package main

import (
	"fmt"
	"go-bsics/shadowing"
)

var a int = 10
var b int = 5

func adder(num1 int, num2 int) int {
	sum := num1 + num2
	fmt.Println(sum)
	return sum
}

func main() {
	// x := 15
	// y := 20

	// adder(a, b)
	// adder(x, y)
	// adder(a, x)

	age := 18

	if age >= 18 {
		phone := "iPhone"
		fmt.Println("You are adult")
		fmt.Println("You can buy", phone, "now with", a, "dollars")
	}

	shadowing.Shadowing()
}
