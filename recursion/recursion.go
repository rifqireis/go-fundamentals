package recursion

// SumTo menghitung jumlah bilangan bulat dari 1 sampai n (1 + 2 + ... + n).
// Jika n <= 0, kembalikan 0.
func SumTo(n int) int {
	if n <= 0 {
		return 0
	}

	return n + SumTo(n-1)
}
