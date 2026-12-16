package main

import "fmt"

const NMAX = 100

type peserta struct {
	nama   string
	nomor  int
	skor   int
}

type arrPeserta [NMAX]peserta

// Procedure bacaData(in/out A : arrPeserta, out n : integer)
func bacaData(A *arrPeserta, n *int) {
	*n = 0
	var nama string
	var nomor, skor int

	for {
		fmt.Scan(&nama)
		if nama == "SELESAI" {
			break
		}
		fmt.Scan(&nomor, &skor)
		A[*n].nama = nama
		A[*n].nomor = nomor
		A[*n].skor = skor
		*n++
	}
}

// Procedure cetakData(in A : arrPeserta, in n : integer)
func cetakData(A arrPeserta, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %d\n", A[i].nama, A[i].nomor, A[i].skor)
	}
}

// Function cariByNomor(A : arrPeserta, n : integer, nomor : integer) -> integer
// Return: indeks jika ditemukan, -1 jika tidak ditemukan
func cariByNomor(A arrPeserta, n int, nomor int) int {
	for i := 0; i < n; i++ {
		if A[i].nomor == nomor {
			return i
		}
	}
	return -1
}

// Function cariMaxSkor(A : arrPeserta, n : integer) -> integer
// Return: indeks peserta dengan skor tertinggi
func cariMaxSkor(A arrPeserta, n int) int {
	if n == 0 {
		return -1
	}
	maxIdx := 0
	for i := 1; i < n; i++ {
		if A[i].skor > A[maxIdx].skor {
			maxIdx = i
		}
	}
	return maxIdx
}

func main() {
	var pesertaList arrPeserta
	var n int

	fmt.Println("Data awal peserta:")
	bacaData(&pesertaList, &n)
	cetakData(pesertaList, n)

	// Cari peserta berdasarkan nomor
	var cariNomor int
	fmt.Scan(&cariNomor)

	idx := cariByNomor(pesertaList, n, cariNomor)
	if idx != -1 {
		fmt.Printf("Peserta ditemukan: %s (nomor %d, skor %d)\n", pesertaList[idx].nama, pesertaList[idx].nomor, pesertaList[idx].skor)
	} else {
		fmt.Printf("Peserta dengan nomor %d tidak ditemukan\n", cariNomor)
	}

	// Cari peserta dengan skor tertinggi
	idxMax := cariMaxSkor(pesertaList, n)
	fmt.Printf("Peserta dengan skor tertinggi: %s (nomor %d, skor %d)\n", pesertaList[idxMax].nama, pesertaList[idxMax].nomor, pesertaList[idxMax].skor)
}
