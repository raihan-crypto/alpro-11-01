package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: PROCEDURE - SOAL 2 (KONVERSI BERAT)
========================================================================

PSEUDOCODE:
program KonversiBerat
kamus
    kg, gram, ons, pon : real

procedure konversiBerat(in kg : real, in/out gram, ons, pon : real)
{ I.S. terdefinisi bilangan riil yang menyatakan berat dalam satuan kilogram (kg)
  F.S. variabel gram, ons, dan pon berisi hasil konversi kilogram dalam satuan gram, ons, dan pon }
algoritma
    gram <- kg * 1000
    ons <- gram / 100
    pon <- gram / 500
endprocedure

algoritma
    input(kg)
    konversiBerat(kg, gram, ons, pon)
    output(gram, "g ", ons, " ons ", pon, " pon")
endprogram
========================================================================
*/

// procedure konversiBerat(in kg : real, in/out gram, ons, pon : real)
// {I.S. terdefinisi bilangan riil yang menyatakan berat dalam satuan kilogram (kg)
//  F.S. variabel gram, ons, dan pon berisi hasil konversi kilogram dalam satuan gram, ons, dan pon}
func konversiBerat(kg float64, gram, ons, pon *float64) {
	*gram = kg * 1000.0
	*ons = *gram / 100.0
	*pon = *gram / 500.0
}

func main() {
	var kg, gram, ons, pon float64

	fmt.Scan(&kg)
	// Pemanggilan prosedur dengan parameter in (kg) dan in/out (&gram, &ons, &pon)
	konversiBerat(kg, &gram, &ons, &pon)

	fmt.Printf("%vg %v ons %v pon\n", gram, ons, pon)
}
