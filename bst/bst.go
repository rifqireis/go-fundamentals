package bst

// Node merepresentasikan satu simpul pada Binary Search Tree.
type Node struct {
	Value int
	Left  *Node
	Right *Node
}

// Insert memasukkan nilai baru ke dalam BST dan mengembalikan root tree.
// Jika nilai sudah ada (duplikat), abaikan tanpa menambah node baru.
func Insert(node *Node, val int) *Node {
	if node == nil {
		newNode := &Node{Value: val}
		return newNode
	}

	if val < node.Value {
		node.Left = Insert(node.Left, val)
		return node
	}
	if val > node.Value {
		node.Right = Insert(node.Right, val)
		return node
	}
	return node
}

// Search mencari apakah target ada di dalam BST.
func Search(node *Node, target int) bool {
	if node == nil {
		return false
	}
	if node.Value == target {
		return true
	}

	if target < node.Value {
		return Search(node.Left, target)
	}
	if target > node.Value {
		return Search(node.Right, target)
	}

	return false
}

// Inorder mengembalikan seluruh nilai BST secara terurut menaik (Left -> Node -> Right).
func Inorder(node *Node) []int {
	if node == nil {
		return nil
	}

	hasil := []int{node.Value}
	hasil = append(Inorder(node.Left), hasil...)
	hasil = append(hasil, Inorder(node.Right)...)

	return hasil
}

func Height(node *Node) int {
	if node == nil {
		return 0
	}

	left := Height(node.Left)
	right := Height(node.Right)

	if left > right {
		return left + 1
	}
	return right + 1
}

// Delete menghapus nilai val dari BST dan mengembalikan root tree yang baru.
// Jika val tidak ditemukan, tree tidak berubah.
func Delete(node *Node, val int) *Node {
	// TODO: implementasikan Delete (0 anak, 1 anak, 2 anak)
	if node == nil {
		return nil
	}

	if val < node.Value {
		node.Left = Delete(node.Left, val)
		return node
	}
	if val > node.Value {
		node.Right = Delete(node.Right, val)
		return node
	}

	if val == node.Value {
		if node.Left == nil && node.Right == nil {
			return nil
		}
		if node.Left == nil {
			return node.Right
		}
		if node.Right == nil {
			return node.Left
		}
		curr := node.Right
		for curr.Left != nil {
			curr = curr.Left
		}
		node.Value = curr.Value
		node.Right = Delete(node.Right, curr.Value)
	}
	return node
}
