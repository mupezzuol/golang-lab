package calculator

import (
	"errors"
	"fmt"
	"testing"
)

// Table-driven test: the idiomatic Go testing style.
func TestSum(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"positive numbers", 2, 3, 5},
		{"with zero", 0, 7, 7},
		{"negative numbers", -2, -3, -5},
		{"mixed signs", -4, 10, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.a, tt.b); got != tt.want {
				t.Errorf("Sum(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSubtractAndMultiply(t *testing.T) {
	if got := Subtract(10, 4); got != 6 {
		t.Errorf("Subtract(10, 4) = %d, want 6", got)
	}
	if got := Multiply(3, 4); got != 12 {
		t.Errorf("Multiply(3, 4) = %d, want 12", got)
	}
}

func TestDivide(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		got, err := Divide(10, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 5 {
			t.Errorf("Divide(10, 2) = %d, want 5", got)
		}
	})

	t.Run("divide by zero", func(t *testing.T) {
		_, err := Divide(1, 0)
		if !errors.Is(err, ErrDivideByZero) {
			t.Errorf("Divide(1, 0) error = %v, want %v", err, ErrDivideByZero)
		}
	})
}

func TestCalculator(t *testing.T) {
	c := New()
	c.Add(5).Add(10).Add(-3)

	if got := c.Total(); got != 12 {
		t.Errorf("Total() = %d, want 12", got)
	}

	c.Reset()
	if got := c.Total(); got != 0 {
		t.Errorf("after Reset, Total() = %d, want 0", got)
	}
}

// Benchmark: run with `go test -bench=. ./...`
func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		Sum(2, 3)
	}
}

// Example: shows up in `go doc` and is verified by `go test`.
func ExampleSum() {
	fmt.Println(Sum(2, 3))
	// Output: 5
}
