// Package loops shows the different shapes of Go's only loop keyword: for.
package loops

// SumTo returns 1 + 2 + ... + n using a classic three-part for loop.
func SumTo(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

// SumSlice returns the sum of all numbers using for ... range.
func SumSlice(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// CountDigits counts the digits of n using a "while-style" for loop.
func CountDigits(n int) int {
	if n < 0 {
		n = -n
	}
	count := 1
	for n >= 10 {
		n /= 10
		count++
	}
	return count
}

// FirstEven returns the first even number and true, or 0 and false if none.
// It uses an infinite for loop with break.
func FirstEven(nums []int) (int, bool) {
	i := 0
	for {
		if i >= len(nums) {
			return 0, false
		}
		if nums[i]%2 == 0 {
			break
		}
		i++
	}
	return nums[i], true
}

// SumOdd sums only the odd numbers, using continue to skip even ones.
func SumOdd(nums []int) int {
	total := 0
	for _, n := range nums {
		if n%2 == 0 {
			continue
		}
		total += n
	}
	return total
}

// CountWords counts how many times each word appears, ranging over a map-building loop.
func CountWords(words []string) map[string]int {
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	return counts
}

// Repeat returns s repeated n times, using range over an integer (Go 1.22+).
func Repeat(s string, n int) string {
	out := ""
	for range n {
		out += s
	}
	return out
}
