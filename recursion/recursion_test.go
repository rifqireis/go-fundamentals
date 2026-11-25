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
