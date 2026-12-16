package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		key := A[i]
		pKey := puluhan(key)
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > pKey || (puluhan(A[j]) == pKey && A[j] > key)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ketemu := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var data arrInt
	var n, d int

	fmt.Scan(&n)
	if n >= 1 && n <= 100 {
		for i := 0; i < n; i++ {
			fmt.Scan(&data[i])
		}
		fmt.Scan(&d)

		insertionSortPuluhan(&data, n)

		fmt.Print("Data setelah sorting: ")
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Print(data[i])
		}
		fmt.Println()

		fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
		cariPuluhan(data, n, d)
	}
}
