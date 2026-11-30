package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: PROCEDURE - SOAL 3 (TERURUT MENURUN)
========================================================================

PSEUDOCODE:
program TerurutMenurun
kamus
    x, y : integer

procedure mengurutkanMenurun(in/out a, b : integer)
{ I.S. terdefinisi bilangan bulat a dan b
  F.S. nilai a > b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan }
kamus
    temp : integer
algoritma
    if a < b then
        temp <- a
        a <- b
        b <- temp
    endif
endprocedure

algoritma
    input(x, y)
    while x != y do
        mengurutkanMenurun(x, y)
        output(x, " ", y)
        input(x, y)
    endwhile
endprogram
========================================================================
*/

// procedure mengurutkanMenurun(in/out a, b : integer)
// {I.S. terdefinisi bilangan bulat a dan b
//  F.S. nilai a > b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan}
func mengurutkanMenurun(a, b *int) {
	if *a < *b {
		*a, *b = *b, *a
	}
}

func main() {
	var x, y int

	for {
		fmt.Scan(&x, &y)
		// Masukan akan berakhir apabila x dan y bernilai sama
		if x == y {
			break
		}
		// Pemanggilan prosedur dengan parameter in/out (&x, &y)
		mengurutkanMenurun(&x, &y)
		fmt.Printf("%d %d\n", x, y)
	}
}
