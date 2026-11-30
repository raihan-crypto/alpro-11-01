package main

import "fmt"

const NMAX = 2022

type nasabah struct {
	idNasabah  string
	nama       string
	namaBank   string
	noRekening string
}

type tabNasabah [NMAX]nasabah

func addNasabah(T *tabNasabah, N *int) {
	if *N >= NMAX {
		fmt.Println("data penuh")
		return
	}
	fmt.Scan(&T[*N].idNasabah, &T[*N].nama, &T[*N].namaBank, &T[*N].noRekening)
	*N++
}

func cetak(T tabNasabah, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].namaBank == X {
			fmt.Printf("Kode: %s , Nasabah: %s , Bank: %s , Rek: %s\n",
				T[i].idNasabah, T[i].nama, T[i].namaBank, T[i].noRekening)
		}
	}
}

func main() {
	var T tabNasabah
	var N int

	// Data dummy 10 nasabah
	data := []nasabah{
		{"JQHK", "Elsa", "BNI", "58541"},
		{"UTBM", "Anna", "Mandiri", "46735"},
		{"VUWR", "Eunice", "Mandiri", "28997"},
		{"YRRZ", "Maul", "BJB", "104022"},
		{"HPTT", "Rayan", "BRI", "59046"},
		{"NWPY", "Bardot", "Nagari", "70739"},
		{"ECJA", "Sultan", "Mandiri", "31953"},
		{"XLYA", "James", "BCA", "581710"},
		{"OBCP", "Hansley", "BJB", "741012"},
		{"ATIS", "Cromwell", "BNI", "33795"},
	}

	// Tambahkan 10 data nasabah
	for i := 0; i < 10; i++ {
		T[N] = data[i]
		N++
	}

	// Tampilkan data nasabah pada bank tertentu
	var bankCari string
	fmt.Scan(&bankCari)
	cetak(T, N, bankCari)
}
