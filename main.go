package main

import "fmt"

func getNumber(num1 int, num2 int) (int, int) {
	sum := num1 + num2
	mul := num1 * num2
	return sum, mul
}

func welcomeMessage() {
	fmt.Println("Welcome to Go Programming")
}

func getUserName() string {
	fmt.Println("Enter Your Name -")
	var name string
	fmt.Scanln(&name)
	return name
}

func getNumbers() (int, int) {
	fmt.Println("Enter your first number -")
	var num1 int
	fmt.Scanln(&num1)
	fmt.Println("Enter your second number")
	var num2 int
	fmt.Scanln(&num2)
	return num1, num2
}

func add(num1 int, num2 int) int {
	sum := num1 + num2
	return sum
}

func displayResult(name string, sum int) {
	fmt.Printf("Hello %s, the sum of your numbers is %d\n", name, sum)
}

// func main() {
// 	welcomeMessage()
// 	fmt.Println("Enter your Name -")
// 	name := getUserName()
// 	num1, num2 := getNumbers()
// 	sum := add(num1, num2)
// 	displayResult(name, sum)

// }
