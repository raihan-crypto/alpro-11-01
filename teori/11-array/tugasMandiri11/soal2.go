package main

import (
	"fmt"
	"math"
)

/*
========================================================================
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 2 (LINGKARAN)
========================================================================

PSEUDOCODE:
program SoalLingkaran
kamus
    constant pi : real = 3.14
    type geoCircle < area, circumference : real >
    type circle < radius : real,
                  color : string,
                  property : geoCircle >
    c : circle

procedure isiData(in/out lingkaran : circle)
{ I.S. data lingkaran telah siap pada piranti masukan (radius dan color)
  F.S. radius dan color dari lingkaran telah terisi dari masukan }
algoritma
    input(lingkaran.radius, lingkaran.color)
endprocedure

procedure hitung(in/out lingkaran : circle)
{ I.S. terdefinisi data lingkaran (radius dan color)
  F.S. area dan circumference dari lingkaran berisi luas dan
       keliling dari lingkaran }
algoritma
    lingkaran.property.area <- pi * lingkaran.radius * lingkaran.radius
    lingkaran.property.circumference <- 2 * pi * lingkaran.radius
endprocedure

algoritma
    isiData(c)
    hitung(c)
    output(c.property.area, " ", c.property.circumference)
endprogram
========================================================================
*/

// Deklarasi tipe bentukan geoCircle
type geoCircle struct {
	area, circumference float64
}

// Deklarasi tipe bentukan circle
type circle struct {
	radius   float64
	color    string
	property geoCircle
}

// procedure isiData(in/out lingkaran : circle)
// {I.S. data lingkaran telah siap pada piranti masukan (radius dan color)
//  F.S. radius dan color dari lingkaran telah terisi dari masukan}
func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius, &lingkaran.color)
}

// procedure hitung(in/out lingkaran : circle)
// {I.S. terdefinisi data lingkaran (radius dan color)
//  F.S. area dan circumference dari lingkaran berisi luas dan
//  keliling dari lingkaran}
func hitung(lingkaran *circle) {
	const pi = 3.14
	area := pi * lingkaran.radius * lingkaran.radius
	circumference := 2 * pi * lingkaran.radius

	// Pembulatan presisi desimal untuk menghindari artefak floating point IEEE-754
	lingkaran.property.area = math.Round(area*100000) / 100000
	lingkaran.property.circumference = math.Round(circumference*100000) / 100000
}

func main() {
	var c circle

	// Mengisi data radius dan warna
	isiData(&c)

	// Menghitung luas (area) dan keliling (circumference)
	hitung(&c)

	// Menampilkan hasil luas dan keliling
	fmt.Println(c.property.area, c.property.circumference)
}
