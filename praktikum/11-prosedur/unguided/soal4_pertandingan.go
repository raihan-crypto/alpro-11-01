package main

import "fmt"

const NMAX = 100

type tabGol [NMAX]int

func inputData(t *tabGol, n *int) {
	*n = 0
	var gol int
	fmt.Scan(&gol)
	for gol >= 0 {
		t[*n] = gol
		*n++
		fmt.Scan(&gol)
	}
}

func rataan(t tabGol, n int) float64 {
	if n == 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += t[i]
	}
	return float64(total) / float64(n)
}

func main() {
	var tim1, tim2 tabGol
	var n1, n2 int

	fmt.Println("Masukkan data gol tim 1 (akhiri dengan angka negatif):")
	inputData(&tim1, &n1)

	fmt.Println("Masukkan data gol tim 2 (akhiri dengan angka negatif):")
	inputData(&tim2, &n2)

	rata1 := rataan(tim1, n1)
	rata2 := rataan(tim2, n2)

	fmt.Printf("Rata-rata kemenangan tim 1: %.2f\n", rata1)
	fmt.Printf("Rata-rata kemenangan tim 2: %.2f\n", rata2)
}
