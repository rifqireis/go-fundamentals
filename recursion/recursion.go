package recursion

// SumTo menghitung jumlah bilangan bulat dari 1 sampai n (1 + 2 + ... + n).
// Jika n <= 0, kembalikan 0.
func SumTo(n int) int {
	if n <= 0 {
		return 0
	}

	return n + SumTo(n-1)
}

// Factorial menghitung n! (n * (n-1) * ... * 1).
// Jika n <= 1, kembalikan 1.
func Factorial(n int) int {
	if n <= 1 {
		return 1
	}

	return n * (Factorial(n - 1))
}

// Fibonacci mengembalikan bilangan Fibonacci ke-n (0, 1, 1, 2, 3, 5, 8, ...).
// Jika n <= 0, kembalikan 0. Jika n == 1, kembalikan 1.
func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}

	return Fibonacci(n-1) + Fibonacci(n-2)
}
