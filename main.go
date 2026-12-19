package main

import (
	"fmt"

	"github.com/fatih/color"
	"go-calc/calc"
)

func main() {
	color.Green("2 + 3 = %.0f", calc.Add(2, 3))
	v, err := calc.Div(10, 2)
	if err != nil {
		panic(err)
	}
	color.Yellow("10 / 2 = %.0f", v)
	fmt.Println("Build OK")
}
