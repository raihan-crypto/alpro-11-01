package main

import (
	"fmt"
	"strings"
)

type Mahasiswa struct {
	nama      string
	uts       int
	uas       int
	tugas     int
	nilaiAkhir float64
}

type TabMahasiswa []Mahasiswa

func hitungNilaiAkhir(uts int, uas int, tugas int) float64 {
	return 0.3*float64(uts) + 0.4*float64(uas) + 0.3*float64(tugas)
}
func insertionSort(T TabMahasiswa) {
	for i := 1; i < len(T); i++ {
		key := T[i]
		j := i - 1

		for j >= 0 && (T[j].nilaiAkhir < key.nilaiAkhir || 
			(T[j].nilaiAkhir == key.nilaiAkhir && strings.Compare(T[j].nama, key.nama) > 0)) {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = key
	}
}

func main() {
	var n int
	fmt.Scan(&n)

	T := make(TabMahasiswa, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].uts, &T[i].uas, &T[i].tugas)
		T[i].nilaiAkhir = hitungNilaiAkhir(T[i].uts, T[i].uas, T[i].tugas)
	}

	insertionSort(T)
	for i := 0; i < n; i++ {
		fmt.Printf("%s %.1f\n", T[i].nama, T[i].nilaiAkhir)
	}
}
