package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: PROCEDURE - SOAL 1 (PAKET DONAT)
========================================================================

PSEUDOCODE:
program PaketDonat
kamus
    total, p12, p6, p1 : integer

procedure kemasDonat(in total : integer, in/out p12, p6, p1 : integer)
{ I.S. terdefinisi bilangan bulat yang menyatakan total donat
  F.S. variabel p12, p6 dan p1 berisi banyak paket isi 12, 6 dan 1 dari total donat }
kamus
    sisa : integer
algoritma
    p12 <- total div 12
    sisa <- total mod 12
    p6 <- sisa div 6
    p1 <- sisa mod 6
endprocedure

algoritma
    input(total)
    kemasDonat(total, p12, p6, p1)
    output(p12, " paket isi 12")
    output(p6, " paket isi 6")
    output(p1, " satuan")
endprogram
========================================================================
*/

// procedure kemasDonat(in total:integer, in/out p12,p6,p1:integer)
// {I.S. terdefinisi bilangan bulat yang menyatakan total donat
//  F.S. variabel p12, p6 dan p1 berisi banyak paket isi 12, 6 dan 1 dari total donat}
func kemasDonat(total int, p12, p6, p1 *int) {
	*p12 = total / 12
	sisa := total % 12
	*p6 = sisa / 6
	*p1 = sisa % 6
}

func main() {
	var total int
	var p12, p6, p1 int

	fmt.Scan(&total)
	// Pemanggilan prosedur dengan parameter in (total) dan in/out (&p12, &p6, &p1)
	kemasDonat(total, &p12, &p6, &p1)

	fmt.Printf("%d paket isi 12\n", p12)
	fmt.Printf("%d paket isi 6\n", p6)
	fmt.Printf("%d satuan\n", p1)
}
