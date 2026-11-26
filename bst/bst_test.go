package bst

import "testing"

func TestInsertAndSearch(t *testing.T) {
	// Tree kosong (nil) harus aman saat di-search
	if Search(nil, 10) {
		t.Fatalf("Search(nil, 10) = true, ingin false")
	}

	// Bangun tree:
	//       10
	//      /  \
	//     5    15
	//    / \     \
	//   3   7     20
	var root *Node
	for _, v := range []int{10, 5, 15, 3, 7, 20, 10} { // 10 kedua adalah duplikat
		root = Insert(root, v)
	}

	if root == nil || root.Value != 10 {
		t.Fatalf("root = %v, ingin Value 10", root)
	}
	if root.Left == nil || root.Left.Value != 5 {
		t.Fatalf("root.Left = %v, ingin Value 5", root.Left)
	}
	if root.Right == nil || root.Right.Value != 15 {
		t.Fatalf("root.Right = %v, ingin Value 15", root.Right)
	}
	if root.Left.Right == nil || root.Left.Right.Value != 7 {
		t.Fatalf("root.Left.Right = %v, ingin Value 7", root.Left.Right)
	}
	// Pastikan duplikat 10 tidak membuat anak baru di kiri/kanan
	if root.Left.Right.Right != nil || root.Right.Left != nil {
		t.Fatalf("duplikat seharusnya diabaikan, tapi ditemukan node tak terduga")
	}

	tests := []struct {
		name   string
		target int
		want   bool
	}{
		{name: "root", target: 10, want: true},
		{name: "leaf kiri", target: 3, want: true},
		{name: "leaf kanan tengah", target: 7, want: true},
		{name: "leaf paling kanan", target: 20, want: true},
		{name: "tidak ada lebih kecil", target: 1, want: false},
		{name: "tidak ada di tengah", target: 12, want: false},
		{name: "tidak ada lebih besar", target: 99, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Search(root, tc.target)
			if got != tc.want {
				t.Errorf("Search(root, %d) = %v, ingin %v", tc.target, got, tc.want)
			}
		})
	}
}

func TestInorder(t *testing.T) {
	if got := Inorder(nil); len(got) != 0 {
		t.Fatalf("Inorder(nil) = %v, ingin slice kosong", got)
	}

	var root *Node
	for _, v := range []int{10, 5, 15, 3, 7, 20} {
		root = Insert(root, v)
	}

	got := Inorder(root)
	want := []int{3, 5, 7, 10, 15, 20}

	if len(got) != len(want) {
		t.Fatalf("Inorder(root) = %v, ingin %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Inorder(root) = %v, ingin %v", got, want)
		}
	}
}
