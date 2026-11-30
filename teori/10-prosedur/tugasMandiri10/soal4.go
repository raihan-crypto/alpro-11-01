package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: PROCEDURE - SOAL 4 (SIMULASI PROGRAM TRACING)
========================================================================
File ini memuat simulasi jalannya program tracing untuk membuktikan
hasil analisis manual dari pilihan parameter a, b, c, dan d.
========================================================================
*/

// Pilihan a) in p, q : integer
// Parameter pass-by-value: p dan q disalin, m tidak berubah.
func procX_a(p, q int) {
	p = p * 2
	q = p + q
}

// Pilihan b) in p : integer, in/out q : integer
// p disalin (5), q menunjuk ke m (&m).
// p = 5 * 2 = 10.
// *q = p + *q = 10 + 5 = 15. Variabel m menjadi 15.
func procX_b(p int, q *int) {
	p = p * 2
	*q = p + *q
}

// Pilihan c) in/out p : integer, in q : integer
// p menunjuk ke m (&m), q disalin (5).
// *p = *p * 2 = 5 * 2 = 10. Variabel m menjadi 10.
// q = *p + q = 10 + 5 = 15. Perubahan q tidak mengubah m.
func procX_c(p *int, q int) {
	*p = *p * 2
	q = *p + q
}

// Pilihan d) in/out p, q : integer
// Keduanya pass-by-reference menunjuk ke variabel yang sama (&m).
// *p = *p * 2 = 5 * 2 = 10. Variabel m menjadi 10, sehingga *q juga 10.
// *q = *p + *q = 10 + 10 = 20. Variabel m menjadi 20.
func procX_d(p, q *int) {
	*p = *p * 2
	*q = *p + *q
}

func main() {
	var m int

	fmt.Println("=== HASIL TRACING SOAL 4 ===")

	// Kasus a
	m = 5
	procX_a(m, m)
	fmt.Printf("a) in p, q : integer                 -> m = %d\n", m)

	// Kasus b
	m = 5
	procX_b(m, &m)
	fmt.Printf("b) in p : integer, in/out q : integer -> m = %d\n", m)

	// Kasus c
	m = 5
	procX_c(&m, m)
	fmt.Printf("c) in/out p : integer, in q : integer -> m = %d\n", m)

	// Kasus d
	m = 5
	procX_d(&m, &m)
	fmt.Printf("d) in/out p, q : integer              -> m = %d\n", m)
}
