package loops

import (
	"maps"
	"testing"
)

func TestSumTo(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{0, 0},
		{1, 1},
		{5, 15},
		{100, 5050},
	}
	for _, tt := range tests {
		if got := SumTo(tt.n); got != tt.want {
			t.Errorf("SumTo(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestSumSlice(t *testing.T) {
	if got := SumSlice([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("SumSlice = %d, want 10", got)
	}
	if got := SumSlice(nil); got != 0 {
		t.Errorf("SumSlice(nil) = %d, want 0", got)
	}
}

func TestCountDigits(t *testing.T) {
	tests := map[string]struct {
		n, want int
	}{
		"zero":     {0, 1},
		"single":   {7, 1},
		"multiple": {12345, 5},
		"negative": {-999, 3},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := CountDigits(tt.n); got != tt.want {
				t.Errorf("CountDigits(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestFirstEven(t *testing.T) {
	got, ok := FirstEven([]int{1, 3, 8, 10})
	if !ok || got != 8 {
		t.Errorf("FirstEven = (%d, %v), want (8, true)", got, ok)
	}

	_, ok = FirstEven([]int{1, 3, 5})
	if ok {
		t.Error("FirstEven on all-odd slice should return false")
	}
}

func TestSumOdd(t *testing.T) {
	if got := SumOdd([]int{1, 2, 3, 4, 5}); got != 9 {
		t.Errorf("SumOdd = %d, want 9", got)
	}
}

func TestCountWords(t *testing.T) {
	got := CountWords([]string{"go", "is", "fun", "go"})
	want := map[string]int{"go": 2, "is": 1, "fun": 1}
	if !maps.Equal(got, want) {
		t.Errorf("CountWords = %v, want %v", got, want)
	}
}

func TestRepeat(t *testing.T) {
	if got := Repeat("ab", 3); got != "ababab" {
		t.Errorf("Repeat = %q, want %q", got, "ababab")
	}
}
