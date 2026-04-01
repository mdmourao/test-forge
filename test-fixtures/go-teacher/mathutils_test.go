package mathutils

import "testing"

// Teacher-provided tests for the MathUtils assignment.
// Students must implement Factorial, Fibonacci, and IsPrime functions.

func TestFactorialZero(t *testing.T) {
	result := Factorial(0)
	if result != 1 {
		t.Errorf("Factorial(0) = %d; want 1", result)
	}
}

func TestFactorialOne(t *testing.T) {
	result := Factorial(1)
	if result != 1 {
		t.Errorf("Factorial(1) = %d; want 1", result)
	}
}

func TestFactorialFive(t *testing.T) {
	result := Factorial(5)
	if result != 120 {
		t.Errorf("Factorial(5) = %d; want 120", result)
	}
}

func TestFactorialTen(t *testing.T) {
	result := Factorial(10)
	if result != 3628800 {
		t.Errorf("Factorial(10) = %d; want 3628800", result)
	}
}

func TestFibonacciZero(t *testing.T) {
	result := Fibonacci(0)
	if result != 0 {
		t.Errorf("Fibonacci(0) = %d; want 0", result)
	}
}

func TestFibonacciOne(t *testing.T) {
	result := Fibonacci(1)
	if result != 1 {
		t.Errorf("Fibonacci(1) = %d; want 1", result)
	}
}

func TestFibonacciTen(t *testing.T) {
	result := Fibonacci(10)
	if result != 55 {
		t.Errorf("Fibonacci(10) = %d; want 55", result)
	}
}

func TestIsPrimeTwo(t *testing.T) {
	if !IsPrime(2) {
		t.Error("IsPrime(2) should be true")
	}
}

func TestIsPrimeFour(t *testing.T) {
	if IsPrime(4) {
		t.Error("IsPrime(4) should be false")
	}
}

func TestIsPrimeSeventeen(t *testing.T) {
	if !IsPrime(17) {
		t.Error("IsPrime(17) should be true")
	}
}

func TestIsPrimeOne(t *testing.T) {
	if IsPrime(1) {
		t.Error("IsPrime(1) should be false")
	}
}
