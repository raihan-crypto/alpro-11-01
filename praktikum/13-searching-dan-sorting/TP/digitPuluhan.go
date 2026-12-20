package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		x := A[i]
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(x) ||
			(puluhan(A[j]) == puluhan(x) && A[j] > x)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = x
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ada := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ada {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ada = true
		}
	}
	if !ada {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)
	insertionSortPuluhan(&A, n)
	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()
	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}