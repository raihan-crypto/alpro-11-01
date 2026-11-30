package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 1 (TITIK TENGAH)
========================================================================

PSEUDOCODE:
program TitikTengah
kamus
    type titik < x, y : real >
    p1, p2, mid : titik

function tengah(P1, P2 : titik) -> titik
{ diterima nilai sumbu dari titik P1 dan P2, untuk mengembalikan
  titik tengah dari P1 dan P2 }
kamus
    hasil : titik
algoritma
    hasil.x <- (P1.x + P2.x) / 2
    hasil.y <- (P1.y + P2.y) / 2
    return hasil
endfunction

algoritma
    input(p1.x, p1.y, p2.x, p2.y)
    mid <- tengah(p1, p2)
    output(mid.x, " ", mid.y)
endprogram
========================================================================
*/

// Deklarasi tipe bentukan titik
type titik struct {
	x, y float64
}

// function tengah(P1, P2 : titik) -> titik
// {diterima nilai sumbu dari titik P1 dan P2, untuk mengembalikan
//  titik tengah dari P1 dan P2}
func tengah(P1, P2 titik) titik {
	var hasil titik
	hasil.x = (P1.x + P2.x) / 2.0
	hasil.y = (P1.y + P2.y) / 2.0
	return hasil
}

func main() {
	var p1, p2 titik

	// Membaca 4 nilai yang menyatakan sumbu x dan y dari masing-masing titik
	fmt.Scan(&p1.x, &p1.y, &p2.x, &p2.y)

	// Memanggil fungsi tengah
	mid := tengah(p1, p2)

	// Menampilkan koordinat x dan y dari titik tengah
	fmt.Println(mid.x, mid.y)
}
