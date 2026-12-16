package main

import "fmt"

const NMAX int = 366

type tabHujan [NMAX]int

func rataRata(A tabHujan, n int) float64 {
	var i, total int
	total = 0
	for i = 0; i < n; i++ {
		total = total + A[i]
	}
	return float64(total) / float64(n)
}

func hitungDiAtas(A tabHujan, n int, r float64) int {
	var i, jumlah int
	jumlah = 0
	for i = 0; i < n; i++ {
		if float64(A[i]) > r {
			jumlah++
		}
	}
	return jumlah
}

func hujanTerlama(A tabHujan, n int, panjang, mulai *int) {
	var i, hitung, awal int
	*panjang = 0
	*mulai = 0
	hitung = 0
	awal = 0

	for i = 0; i < n; i++ {
		if A[i] > 0 {
			if hitung == 0 {
				awal = i + 1
			}
			hitung++
			if hitung > *panjang {
				*panjang = hitung
				*mulai = awal
			}
		} else {
			hitung = 0
		}
	}
}

func main() {
	var A tabHujan
	var i, n, diAtas, panjang, mulai int
	var rata float64

	fmt.Scan(&n)
	if n >= 1 && n <= NMAX {
		for i = 0; i < n; i++ {
			fmt.Scan(&A[i])
		}

		rata = rataRata(A, n)
		diAtas = hitungDiAtas(A, n, rata)
		hujanTerlama(A, n, &panjang, &mulai)

		fmt.Printf("Rata-rata curah hujan: %.2f\n", rata)
		fmt.Printf("Hari di atas rata-rata: %d\n", diAtas)
		if panjang == 0 {
			fmt.Println("Tidak ada hari hujan")
		} else {
			fmt.Printf("Hujan berturut-turut terlama: %d hari (mulai hari ke-%d)\n", panjang, mulai)
		}
	}
}
