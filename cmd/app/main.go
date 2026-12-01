// Command app is a small entry point that uses the internal packages.
package main

import (
	"fmt"
	"log"

	"github.com/mupezzuol/golang-lab/internal/calculator"
	"github.com/mupezzuol/golang-lab/internal/loops"
)

func main() {
	fmt.Println("Sum(2, 3) =", calculator.Sum(2, 3))

	result, err := calculator.Divide(10, 0)
	if err != nil {
		log.Println("error:", err)
	} else {
		fmt.Println("Divide(10, 0) =", result)
	}

	c := calculator.New()
	c.Add(5).Add(10)
	fmt.Println("Calculator total =", c.Total())

	fmt.Println("SumTo(10) =", loops.SumTo(10))
	fmt.Println("SumSlice([1 2 3]) =", loops.SumSlice([]int{1, 2, 3}))
}
