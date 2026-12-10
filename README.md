# go-fundamentals

Repo latihan Go Backend Mentor (Fase 0): rekursi linear/bercabang, Binary Search Tree (BST), dan unit test.

## Menjalankan Test

```bash
go test -v ./...
```

---

# Base Case Cheat-Sheet

## Rekursi Linear

### Penjumlahan (1 + 2 + 3 + ... + n)
- **Base case:** `n <= 0` → `return 0`
- **Recursive case:** `n + SumTo(n - 1)`

### Perkalian (Faktorial: n!)
- **Base case:** `n <= 1` → `return 1` (kalau return `0`, hasil perkalian di atasnya ikut jadi `0`)
- **Recursive case:** `n * Factorial(n - 1)`

## Rekursi Bercabang (Fibonacci)
- **Base case:**
  - `n <= 0` → `return 0`
  - `n == 1` → `return 1`
- **Recursive case:** `Fibonacci(n - 1) + Fibonacci(n - 2)`

---

## BST (Binary Search Tree)

### Insert
- **Base case:** `node == nil` → buat node baru dan `return` alamatnya (`&Node{...}`)
- **Recursive case:** jika `val < node.Val`, kaitkan `node.Left = Insert(node.Left, val)`; sebaliknya jika `val > node.Val`, kaitkan `node.Right = Insert(node.Right, val)`.

### Search
- **Base case:**
  - `node == nil` → `return false` (jalan buntu, nilai tidak ada)
  - `val == node.Val` → `return true` (ketemu)
- **Recursive case:**
  - `val < node.Val` → cari ke kiri (`Search(node.Left, val)`)
  - `val > node.Val` → cari ke kanan (`Search(node.Right, val)`)

### Inorder
- **Base case:** `node == nil` → `return nil`
- **Recursive case:**
  1. Kumpulkan hasil dari cabang kiri: `Inorder(node.Left)`
  2. Masukkan nilai node saat ini (`node.Val`)
  3. Gabungkan dengan hasil cabang kanan: `Inorder(node.Right)`
  4. Kembalikan slice hasil.

### Height
- **Base case:** `node == nil` → `return 0`
- **Recursive case:**
  - Hitung tinggi kiri (`left = Height(node.Left)`) dan kanan (`right = Height(node.Right)`).
  - Bandingkan `left` dan `right`: ambil yang lebih besar lalu tambah `1` (`max(left, right) + 1`).

### Delete
- **Base case:** `node == nil` → `return nil`. Jika `val == node.Val`, hapus node saat ini (3 kondisi).
- **Recursive case:**
  - Jika `val < node.Val`, lakukan penghapusan ke kiri dan kaitkan ulang: `node.Left = Delete(node.Left, val)`.
  - Jika `val > node.Val`, lakukan penghapusan ke kanan dan kaitkan ulang: `node.Right = Delete(node.Right, val)`.
- **Jika nilai ketemu (`val == node.Val`), 3 kondisi:**
  1. **0 anak** (tidak punya kiri & kanan): hapus langsung (`return nil`).
  2. **1 anak:**
     - Jika punya kiri, tidak punya kanan → `return node.Left`.
     - Jika punya kanan, tidak punya kiri → `return node.Right`.
     - *Catatan:* yang diganti adalah alamat yang dikembalikan ke parent, jadi parent langsung nyambung ke anak tersebut; node lama tidak lagi dirujuk dan dibersihkan oleh GC.
  3. **2 anak:** cari nilai terkecil di cabang kanan (loop ke paling kiri dari `node.Right`), salin nilainya ke `node.Val` saat ini, lalu hapus node duplikat di cabang kanan dengan `node.Right = Delete(node.Right, successorVal)`.
