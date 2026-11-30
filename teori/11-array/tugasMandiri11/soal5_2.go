package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
========================================================================
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 5 (BUKU 2)
========================================================================

PSEUDOCODE:
program TokoBuku2
kamus
    constant MAX : integer = 500
    type buku < kode : string,
                judul : string,
                penerbit : string,
                tahunTerbit : integer >
    type tabBuku : array [0..499] of buku
    T : tabBuku
    N, i : integer
    cariPenerbit : string
    dummyBuku : array [0..9] of buku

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
    // d. Main program berdasarkan penjelasan poin e dan f:
    // e. Tambahkan 10 data buku (gunakan looping dengan 10 iterasi dan data dummy/sembarang)
    for i <- 0 to 9 do
        tambahBuku(T, N, dummyBuku[i])
    endfor
    // f. Tampilkan data buku pada penerbit tertentu (misalnya pada contoh Gramedia)
    cariPenerbit <- "Gramedia"
    cetak(T, N, cariPenerbit)
endprogram
========================================================================
*/

const MAX_BUKU int = 500

// a. Tipe bentukan buku
type buku struct {
	kode        string
	judul       string
	penerbit    string
	tahunTerbit int
}

// b. Tipe array tabBuku dengan kapasitas 500 buku
type tabBuku [MAX_BUKU]buku

// c.1. procedure tambahBuku(in/out T : tabBuku, in/out N : integer)
func tambahBuku(T *tabBuku, N *int, b buku) {
	if *N >= MAX_BUKU {
		fmt.Println("data penuh")
		return
	}
	T[*N] = b
	*N++
}

// c.2. procedure cetak(in T : tabBuku, N : integer, X : string)
func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if strings.EqualFold(T[i].penerbit, X) {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n",
				T[i].kode, T[i].judul, T[i].penerbit, T[i].tahunTerbit)
		}
	}
}

// Helper untuk parse masukan dari format teks contoh
func parseBuku(line string) (buku, bool) {
	parts := strings.Fields(line)
	if len(parts) < 4 {
		return buku{}, false
	}
	kode := parts[0]
	tahun, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return buku{}, false
	}
	penerbit := parts[len(parts)-2]
	judul := strings.Join(parts[1:len(parts)-2], " ")

	return buku{
		kode:        kode,
		judul:       judul,
		penerbit:    penerbit,
		tahunTerbit: tahun,
	}, true
}

// d. Buatlah sebuah main program berdasarkan penjelasan pada poin e dan f.
func main() {
	var T tabBuku
	var N int

	// Cek apakah ada masukan dari terminal/stdin (seperti contoh pada tabel tugas)
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text != "" {
			lines = append(lines, text)
		}
	}

	if len(lines) > 0 {
		// Menjalankan sesuai contoh masukan tabel
		cariPenerbit := lines[len(lines)-1]
		bookLines := lines[:len(lines)-1]

		for _, bl := range bookLines {
			b, ok := parseBuku(bl)
			if ok {
				tambahBuku(&T, &N, b)
			}
		}

		cetak(T, N, cariPenerbit)
	} else {
		// e. Tambahkan 10 data buku (gunakan looping dengan 10 iterasi dan data dummy/sembarang)
		dummy := [10]buku{
			{"BK01", "Alia Bercerita", "Erlangga", 2015},
			{"BK02", "Bumi Berputar", "Gramedia", 2018},
			{"BK03", "Cinta Semesta", "Mizan", 2016},
			{"BK04", "Dunia Kata", "Gramedia", 2020},
			{"BK05", "Elang Muda", "Bentang", 2012},
			{"BK06", "Fajar Baru", "Erlangga", 2019},
			{"BK07", "Gita Cinta", "Gramedia", 2021},
			{"BK08", "Hutan Sunyi", "Mizan", 2014},
			{"BK09", "Indah Alam", "Gramedia", 2022},
			{"BK10", "Jejak Langkah", "Bentang", 2017},
		}

		// Looping dengan 10 iterasi
		for i := 0; i < 10; i++ {
			tambahBuku(&T, &N, dummy[i])
		}

		// f. Tampilkan data buku pada penerbit tertentu (misalnya pada contoh Gramedia)
		cariPenerbit := "Gramedia"
		cetak(T, N, cariPenerbit)
	}
}
