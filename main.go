package main

import (
	"fmt"

	"go-calc/calc"
)

func main() {
	fmt.Printf("2 + 3 = %.0f\n", calc.Add(2, 3))
	v, err := calc.Div(10, 2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("10 / 2 = %.0f\n", v)
	fmt.Println("Build OK")
}
