package shadowing

import "fmt"

var a = 10

func Shadowing() {
	age := 18
	if age >= 30 {
		a := 20
		fmt.Println("printing shadow value of a - ", a)
	}
	fmt.Println("printing global value of a - ", a)
}
