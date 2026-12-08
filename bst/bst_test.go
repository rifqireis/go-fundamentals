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

func TestHeight(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{name: "pohon kosong", values: nil, want: 0},
		{name: "1 node", values: []int{10}, want: 1},
		{name: "tidak seimbang", values: []int{10, 5, 15, 2}, want: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var root *Node
			for _, v := range tc.values {
				root = Insert(root, v)
			}

			got := Height(root)

			if got != tc.want {
				t.Errorf("Height() = %d, ingin %d", got, tc.want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	// Tree awal:
	//       10
	//      /  \
	//     5    15
	//    / \     \
	//   3   7     20
	buildTree := func() *Node {
		var root *Node
		for _, v := range []int{10, 5, 15, 3, 7, 20} {
			root = Insert(root, v)
		}
		return root
	}

	// Kasus 0: tree kosong
	if got := Delete(nil, 10); got != nil {
		t.Fatalf("Delete(nil, 10) = %v, ingin nil", got)
	}

	// Kasus 1: hapus leaf (0 anak) -> hapus 3
	root := buildTree()
	root = Delete(root, 3)
	if Search(root, 3) {
		t.Errorf("3 seharusnya sudah terhapus")
	}
	if got := Inorder(root); len(got) != 5 || got[0] != 5 {
		t.Errorf("setelah hapus 3, Inorder = %v, ingin [5 7 10 15 20]", got)
	}

	// Kasus 2: hapus node dengan 1 anak -> hapus 15 (punya anak kanan 20)
	root = buildTree()
	root = Delete(root, 15)
	if Search(root, 15) {
		t.Errorf("15 seharusnya sudah terhapus")
	}
	if !Search(root, 20) {
		t.Errorf("20 (anak dari 15) seharusnya masih ada")
	}

	// Kasus 3: hapus node dengan 2 anak -> hapus 5 (anak: 3 dan 7)
	root = buildTree()
	root = Delete(root, 5)
	if Search(root, 5) {
		t.Errorf("5 seharusnya sudah terhapus")
	}
	if !Search(root, 3) || !Search(root, 7) {
		t.Errorf("anak 3 dan 7 seharusnya masih ada setelah hapus 5")
	}

	// Kasus 4: hapus root dengan 2 anak -> hapus 10
	root = buildTree()
	root = Delete(root, 10)
	if Search(root, 10) {
		t.Errorf("10 (root) seharusnya sudah terhapus")
	}
	want := []int{3, 5, 7, 15, 20}
	got := Inorder(root)
	if len(got) != len(want) {
		t.Fatalf("setelah hapus root 10, Inorder = %v, ingin %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("setelah hapus root 10, Inorder = %v, ingin %v", got, want)
		}
	}

	// Kasus 5: hapus nilai yang tidak ada -> tree tetap utuh
	root = buildTree()
	root = Delete(root, 99)
	if len(Inorder(root)) != 6 {
		t.Errorf("hapus nilai tidak ada seharusnya tidak mengubah jumlah node")
	}
}
