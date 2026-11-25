package recursion

import "testing"

func TestSumTo(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "negatif", n: -3, want: 0},
		{name: "nol", n: 0, want: 0},
		{name: "satu", n: 1, want: 1},
		{name: "tiga", n: 3, want: 6},
		{name: "lima", n: 5, want: 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SumTo(tt.n)
			if got != tt.want {
				t.Errorf("SumTo(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "negatif", n: -2, want: 1},
		{name: "nol", n: 0, want: 1},
		{name: "satu", n: 1, want: 1},
		{name: "empat", n: 4, want: 24},
		{name: "lima", n: 5, want: 120},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Factorial(tt.n)
			if got != tt.want {
				t.Errorf("Factorial(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "negatif", n: -2, want: 0},
		{name: "nol", n: 0, want: 0},
		{name: "satu", n: 1, want: 1},
		{name: "dua", n: 2, want: 1},
		{name: "lima", n: 5, want: 5},
		{name: "tujuh", n: 7, want: 13},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Fibonacci(tt.n)
			if got != tt.want {
				t.Errorf("Fibonacci(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}
