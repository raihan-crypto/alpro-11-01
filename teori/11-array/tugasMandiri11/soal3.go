package main

import "fmt"

/*
========================================================================
TUGAS INDIVIDU: TIPE BENTUKAN DAN ARRAY - SOAL 3 (LARIK ZIGZAG)
========================================================================

PSEUDOCODE:
program LarikZigzag
kamus
    constant MAX : integer = 128
    type tabInt : array [0..127] of integer
    arr : tabInt
    n, i : integer

procedure isiArray(in/out t : tabInt, in n : integer)
{ I.S. terdefinisi bilangan n
  F.S. array t terisi sejumlah n data bilangan bulat dari piranti masukan }
kamus
    i : integer
algoritma
    for i <- 0 to n - 1 do
        input(t[i])
    endfor
endprocedure

procedure balikArray(in/out t : tabInt, in n : integer)
{ I.S. terdefinisi array t berisi n elemen
  F.S. urutan elemen pada array t terbalik (reverse) }
kamus
    i, temp : integer
algoritma
    for i <- 0 to (n div 2) - 1 do
        temp <- t[i]
        t[i] <- t[n - 1 - i]
        t[n - 1 - i] <- temp
    endfor
endprocedure

function isZigzag(t : tabInt, n : integer) -> boolean
{ Diberikan array t berukuran n, mengembalikan true jika t membentuk pola zigzag,
  yaitu setiap elemen berselang-seling lebih besar dan lebih kecil dari tetangganya }
kamus
    i : integer
    isPeak, isValley : boolean
algoritma
    if n <= 1 then
        return true
    endif
    if n = 2 then
        return t[0] != t[1]
    endif
    for i <- 1 to n - 2 do
        isPeak <- (t[i] > t[i - 1]) and (t[i] > t[i + 1])
        isValley <- (t[i] < t[i - 1]) and (t[i] < t[i + 1])
        if not (isPeak or isValley) then
            return false
        endif
    endfor
    return true
endfunction

algoritma
    input(n)
    isiArray(arr, n)
    if isZigzag(arr, n) then
        output(true)
    else
        output(false)
    endif
    balikArray(arr, n)
    for i <- 0 to n - 1 do
        output(arr[i], " ")
    endfor
endprogram
========================================================================
*/

const MAX int = 128

// a. Sebuah tipe array of integer yang berkapasitas 128
type tabInt [MAX]int

// b. Buatlah procedure untuk pengisian array tersebut dengan sejumlah n bilangan
func isiArray(t *tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&t[i])
	}
}

// c. Buatlah procedure untuk membalik (reverse) isi dari array
func balikArray(t *tabInt, n int) {
	for i := 0; i < n/2; i++ {
		t[i], t[n-1-i] = t[n-1-i], t[i]
	}
}

// d. Buatlah function untuk mengecek apakah suatu array memiliki pola zigzag!
// Pola zigzag terbentuk apabila setiap elemen berselang-seling lebih besar
// dan lebih kecil dari tetangganya (naik-turun-naik-turun, atau sebaliknya).
func isZigzag(t tabInt, n int) bool {
	if n <= 1 {
		return true
	}
	if n == 2 {
		return t[0] != t[1]
	}
	for i := 1; i < n-1; i++ {
		isPeak := t[i] > t[i-1] && t[i] > t[i+1]
		isValley := t[i] < t[i-1] && t[i] < t[i+1]
		if !isPeak && !isValley {
			return false
		}
	}
	return true
}

// e. Program utama untuk menguji ketiga subprogram yang telah dibuat
func main() {
	var arr tabInt
	var n int

	// Membaca banyak elemen array
	fmt.Scan(&n)
	if n > MAX {
		n = MAX
	}

	// b. Pengisian array
	isiArray(&arr, n)

	// d. Mengecek apakah array zigzag
	fmt.Println("Apakah pola zigzag:", isZigzag(arr, n))

	// c. Membalik (reverse) array
	balikArray(&arr, n)

	// Menampilkan array setelah dibalik
	fmt.Print("Array setelah dibalik: ")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(arr[i])
	}
	fmt.Println()

	// Mengecek kembali apakah setelah dibalik tetap zigzag
	fmt.Println("Apakah setelah dibalik tetap zigzag:", isZigzag(arr, n))
}
