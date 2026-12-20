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
