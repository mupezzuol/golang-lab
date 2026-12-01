// Package calculator provides basic arithmetic operations.
package calculator

import "errors"

// ErrDivideByZero is returned when dividing by zero.
var ErrDivideByZero = errors.New("calculator: divide by zero")

// Sum returns the sum of two integers.
func Sum(a, b int) int {
	return a + b
}

// Subtract returns a minus b.
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns a times b.
func Multiply(a, b int) int {
	return a * b
}

// Divide returns a divided by b, or ErrDivideByZero if b is zero.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

// Calculator is a simple struct with state: it remembers its running total.
type Calculator struct {
	total int
}

// New returns a Calculator starting at zero.
func New() *Calculator {
	return &Calculator{}
}

// Add adds n to the running total and returns the calculator for chaining.
func (c *Calculator) Add(n int) *Calculator {
	c.total += n
	return c
}

// Total returns the current running total.
func (c *Calculator) Total() int {
	return c.total
}

// Reset sets the running total back to zero.
func (c *Calculator) Reset() {
	c.total = 0
}
