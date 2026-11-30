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
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 4 (NILAI UJIAN)
========================================================================

PSEUDOCODE:
program NilaiUjian
kamus
    type tabNilai < array [1..100] of integer >
    kelasA, kelasB : tabNilai
    nA, nB : integer

procedure inputData(in/out t : tabNilai, out n : integer)
{ I.S. data nilai suatu kelas telah siap pada piranti masukan
  F.S. t berisi n data nilai suatu kelas, berakhir jika nilai negatif }
kamus
    val : integer
algoritma
    n <- 0
    input(val)
    while val >= 0 and n < 100 do
        t[n] <- val
        n <- n + 1
        input(val)
    endwhile
endprocedure

function tertinggi(t : tabNilai, n : integer) -> integer
{ diberikan array t yang berisi n data nilai, untuk mengembalikan
  nilai tertinggi }
kamus
    max, i : integer
algoritma
    max <- t[0]
    for i <- 1 to n - 1 do
        if t[i] > max then
            max <- t[i]
        endif
    endfor
    return max
endfunction

algoritma
    inputData(kelasA, nA)
    inputData(kelasB, nB)
    output(tertinggi(kelasA, nA))
    output(tertinggi(kelasB, nB))
endprogram
========================================================================
*/

const MAX int = 100

// type tabNilai < array [1..100] of integer >
type tabNilai [MAX]int

var scanner = bufio.NewScanner(os.Stdin)

// procedure inputData(in/out t : tabNilai, out n : integer)
// {I.S. data nilai suatu kelas telah siap pada piranti masukan
//  F.S. t berisi n data nilai suatu kelas}
func inputData(t *tabNilai, n *int) {
	*n = 0
	if scanner.Scan() {
		line := scanner.Text()
		tokens := strings.Fields(line)
		for _, tok := range tokens {
			val, err := strconv.Atoi(tok)
			if err != nil {
				// Mengabaikan token non-angka seperti "Kelas" atau "A:" / "B:"
				continue
			}
			// Masukan pada setiap barisnya berakhir apabila bilangan yang diberikan adalah negatif
			if val < 0 || *n >= MAX {
				break
			}
			t[*n] = val
			*n++
		}
	}
}

// function tertinggi(t : tabNilai, n : integer) -> integer
// {diberikan array t yang berisi n data nilai, untuk mengembalikan
//  nilai tertinggi}
func tertinggi(t tabNilai, n int) int {
	if n <= 0 {
		return 0
	}
	max := t[0]
	for i := 1; i < n; i++ {
		if t[i] > max {
			max = t[i]
		}
	}
	return max
}

// program NilaiUjian
// {program untuk menyimpan data nilai 2 kelas, dan menampilkan nilai
//  tertinggi setiap kelasnya}
func main() {
	var kelasA, kelasB tabNilai
	var nA, nB int

	inputData(&kelasA, &nA)
	inputData(&kelasB, &nB)

	fmt.Println(tertinggi(kelasA, nA))
	fmt.Println(tertinggi(kelasB, nB))
}
