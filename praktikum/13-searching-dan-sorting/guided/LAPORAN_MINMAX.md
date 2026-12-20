# Tugas Praktikum Terbimbing Modul 13 - Find Min Max

Nama: Raihan Ahmad Rahmadhani
NIM: 109092600025

---

## Soal: Mencari Nilai Terkecil, Terbesar, dan Nilai Kedua

Buatlah program untuk mencari nilai terkecil dan terbesar dari sejumlah N bilangan bulat yang disimpan dalam array, beserta indeksnya. Selain itu, program juga harus mencari nilai terkecil kedua dan nilai terbesar kedua.

Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari nilai terkecil, sedangkan nilai terbesar kedua adalah nilai terbesar yang lebih kecil dari nilai terbesar. Jika nilai tersebut tidak ada (misalnya semua elemen bernilai sama), tampilkan "tidak ada".

---

## Source Code

```go
package main

import "fmt"

const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n int

	fmt.Scan(&n)
	inputData(&data, n)
	printData(data, n)

	idxMin := idxMin(data, n)
	idxMax := idxMax(data, n)

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", data[idxMin], idxMin)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", data[idxMax], idxMax)

	var adaMin bool
	var nilaiMin int
	keduaTerkecil(data, n, data[idxMin], &adaMin, &nilaiMin)
	if adaMin {
		fmt.Printf("Terkecil kedua: %d\n", nilaiMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	var adaMax bool
	var nilaiMax int
	keduaTerbesar(data, n, data[idxMax], &adaMax, &nilaiMax)
	if adaMax {
		fmt.Printf("Terbesar kedua: %d\n", nilaiMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Print("Data:\n")
	for i := 0; i < n; i++ {
		fmt.Printf("%d", A[i])
		if i < n-1 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n, min int, ada *bool, nilai *int) {
	*ada = false
	*nilai = 0
	
	idxCalonMin := -1
	for i := 0; i < n; i++ {
		if A[i] > min {
			if idxCalonMin == -1 || A[i] < A[idxCalonMin] {
				idxCalonMin = i
			}
		}
	}
	
	if idxCalonMin != -1 {
		*ada = true
		*nilai = A[idxCalonMin]
	}
}

func keduaTerbesar(A arrInt, n, maks int, ada *bool, nilai *int) {
	*ada = false
	*nilai = 0
	
	idxCalonMax := -1
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if idxCalonMax == -1 || A[i] > A[idxCalonMax] {
				idxCalonMax = i
			}
		}
	}
	
	if idxCalonMax != -1 {
		*ada = true
		*nilai = A[idxCalonMax]
	}
}
```

---

## Output Terminal

### Test Case 1: Data Campuran

```bash
mac@macs-MacBook-Pro-2 guided % go run minmax.go << 'EOF'
5
31 4 53 45 10
EOF
Data:
31 4 53 45 10
Nilai terkecil: 4 (indeks ke-1)
Nilai terbesar: 53 (indeks ke-2)
Terkecil kedua: 10
Terbesar kedua: 45
mac@macs-MacBook-Pro-2 guided %
```

### Test Case 2: Data Urut Menurun-Naik

```bash
mac@macs-MacBook-Pro-2 guided % go run minmax.go << 'EOF'
10
1 10 2 9 3 8 4 7 5 6
EOF
Data:
1 10 2 9 3 8 4 7 5 6
Nilai terkecil: 1 (indeks ke-0)
Nilai terbesar: 10 (indeks ke-1)
Terkecil kedua: 2
Terbesar kedua: 9
mac@macs-MacBook-Pro-2 guided %
```

### Test Case 3: Data Acak Besar

```bash
mac@macs-MacBook-Pro-2 guided % go run minmax.go << 'EOF'
7
111 222 333 44 55 6 7
EOF
Data:
111 222 333 44 55 6 7
Nilai terkecil: 6 (indeks ke-5)
Nilai terbesar: 333 (indeks ke-2)
Terkecil kedua: 7
Terbesar kedua: 222
mac@macs-MacBook-Pro-2 guided %
```

### Test Case 4: Semua Nilai Sama

```bash
mac@macs-MacBook-Pro-2 guided % go run minmax.go << 'EOF'
4
8 8 8 8
EOF
Data:
8 8 8 8
Nilai terkecil: 8 (indeks ke-0)
Nilai terbesar: 8 (indeks ke-0)
Terkecil kedua: tidak ada
Terbesar kedua: tidak ada
mac@macs-MacBook-Pro-2 guided %
```
