package main

import (
	"fmt"
	"strings"
)

/*
========================================================================
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 5 (BUKU 1)
========================================================================

PSEUDOCODE:
program TokoBuku1
kamus
    constant MAX : integer = 500
    type buku < kode : string,
                judul : string,
                penerbit : string,
                tahunTerbit : integer >
    type tabBuku : array [0..499] of buku
    T : tabBuku
    N : integer
    cariPenerbit : string

procedure tambahBuku(in/out T : tabBuku, in/out N : integer, in b : buku)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku
  F.S. array T bertambah 1 buku baru, tampilkan "data penuh"
       apabila array telah penuh }
algoritma
    if N >= MAX then
        output("data penuh")
    else
        T[N] <- b
        N <- N + 1
    endif
endprocedure

procedure cetak(in T : tabBuku, in N : integer, in X : string)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku, dan string X
  F.S. menampilkan data buku yang diterbitkan oleh penerbit X }
kamus
    i : integer
algoritma
    for i <- 0 to N - 1 do
        if T[i].penerbit = X then
            output("Kode: ", T[i].kode, ", Judul: ", T[i].judul, ", Penerbit: ", T[i].penerbit, ", Tahun: ", T[i].tahunTerbit)
        endif
    endfor
endprocedure

algoritma
    N <- 0
    // Pengujian penambahan buku dan cetak
endprogram
========================================================================
*/

const MAX_BUKU int = 500

// a. Buatlah sebuah tipe bentukan buku digunakan untuk menyimpan data buku
// (kode buku, judul buku, nama penerbit, dan tahun terbit) pada suatu toko buku.
type buku struct {
	kode        string
	judul       string
	penerbit    string
	tahunTerbit int
}

// b. Buatlah sebuah tipe array tabBuku dengan kapasitas 500 buku.
type tabBuku [MAX_BUKU]buku

// c.1. procedure tambahBuku(in/out T : tabBuku, in/out N : integer)
// {I.S. terdefinisi array T yang berisi data sejumlah N buku
//  F.S. array T bertambah 1 buku baru, tampilkan "data penuh"
//  apabila array telah penuh}
func tambahBuku(T *tabBuku, N *int, b ...buku) {
	if *N >= MAX_BUKU {
		fmt.Println("data penuh")
		return
	}
	if len(b) > 0 {
		T[*N] = b[0]
	} else {
		var baru buku
		fmt.Scan(&baru.kode, &baru.judul, &baru.penerbit, &baru.tahunTerbit)
		T[*N] = baru
	}
	*N++
}

// c.2. procedure cetak(in T : tabBuku, N : integer, X : string)
// {I.S. terdefinisi array T yang berisi data sejumlah N buku, dan string X
//  F.S. menampilkan data buku yang diterbitkan oleh penerbit X}
func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if strings.EqualFold(T[i].penerbit, X) {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n",
				T[i].kode, T[i].judul, T[i].penerbit, T[i].tahunTerbit)
		}
	}
}

func main() {
	var T tabBuku
	var N int

	fmt.Println("=== PENGUJIAN SOAL BUKU (1) ===")

	// Menambahkan contoh data buku
	tambahBuku(&T, &N, buku{"BK01", "Alia Bercerita", "Erlangga", 2015})
	tambahBuku(&T, &N, buku{"BK02", "Bumi Berputar", "Gramedia", 2018})
	tambahBuku(&T, &N, buku{"BK03", "Cinta Semesta", "Mizan", 2016})
	tambahBuku(&T, &N, buku{"BK04", "Dunia Kata", "Gramedia", 2020})

	fmt.Printf("Jumlah buku terdaftar: %d\n\n", N)

	// Menguji procedure cetak untuk penerbit "Gramedia"
	fmt.Println("Hasil cetak buku dengan penerbit 'Gramedia':")
	cetak(T, N, "Gramedia")
}
