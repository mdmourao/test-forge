package mathutils

// Factorial returns n! - but this implementation has a bug for n=0
func Factorial(n int) int {
	// Bug: doesn't handle 0 correctly, returns 0 instead of 1
	result := n
	for i := n - 1; i > 1; i-- {
		result *= i
	}
	return result
}

// Fibonacci returns the nth Fibonacci number - but has off-by-one bug
func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	a, b := 0, 1
	// Bug: off-by-one, iterates one too many times
	for i := 1; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// IsPrime - this one is correct
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
