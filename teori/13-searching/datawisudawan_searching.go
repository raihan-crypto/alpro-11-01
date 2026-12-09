package main

import (
	"fmt"
)

const nMAX = 1000

type Wisudawan struct {
	nim      string
	nama     string
	eprt     float32
	semester int
	ipk      float32
}

type TabWisudawan [nMAX]Wisudawan

// Procedure isiData: membaca data wisudawan
func isiData(T *TabWisudawan, n *int) {
	fmt.Print("Masukkan jumlah data wisudawan: ")
	fmt.Scan(n)
	fmt.Println()

	for i := 0; i < *n; i++ {
		fmt.Printf("Data Wisudawan %d\n", i+1)
		fmt.Print("  NIM: ")
		fmt.Scan(&T[i].nim)
		fmt.Print("  Nama: ")
		fmt.Scan(&T[i].nama)
		fmt.Print("  EPRT: ")
		fmt.Scan(&T[i].eprt)
		fmt.Print("  Semester: ")
		fmt.Scan(&T[i].semester)
		fmt.Print("  IPK: ")
		fmt.Scan(&T[i].ipk)
		fmt.Println()
	}
}

// Function cariEPRTTertinggi: mencari data wisudawan dengan EPRT tertinggi
func cariEPRTTertinggi(T TabWisudawan, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].eprt > T[idx].eprt {
			idx = i
		}
	}
	return idx
}

// Function cariIPKTerendah: mencari data wisudawan dengan IPK terendah
func cariIPKTerendah(T TabWisudawan, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].ipk < T[idx].ipk {
			idx = i
		}
	}
	return idx
}

// Function cariRataIPK: menghitung rata-rata IPK dari semua wisudawan
func cariRataIPK(T TabWisudawan, n int) float32 {
	var total float32
	for i := 0; i < n; i++ {
		total += T[i].ipk
	}
	return total / float32(n)
}

// Function countIPKDiAtasRata: menghitung banyaknya wisudawan dengan IPK di atas rata-rata
func countIPKDiAtasRata(T TabWisudawan, n int) int {
	rata := cariRataIPK(T, n)
	count := 0
	for i := 0; i < n; i++ {
		if T[i].ipk > rata {
			count++
		}
	}
	return count
}

// Function tampilkan: menampilkan data wisudawan tertentu
func tampilkan(T TabWisudawan, idx int) {
	fmt.Printf("NIM: %s\n", T[idx].nim)
	fmt.Printf("Nama: %s\n", T[idx].nama)
	fmt.Printf("EPRT: %.2f\n", T[idx].eprt)
	fmt.Printf("Semester: %d\n", T[idx].semester)
	fmt.Printf("IPK: %.2f\n", T[idx].ipk)
}

func main() {
	var T TabWisudawan
	var n int

	// Input data
	isiData(&T, &n)

	if n < 1 || n > nMAX {
		fmt.Println("Tidak ada data")
		return
	}

	// Mencari EPRT tertinggi
	idxMaxEPRT := cariEPRTTertinggi(T, n)
	fmt.Println("=== EPRT Tertinggi ===")
	tampilkan(T, idxMaxEPRT)
	fmt.Println()

	// Mencari IPK terendah
	idxMinIPK := cariIPKTerendah(T, n)
	fmt.Println("=== IPK Terendah ===")
	tampilkan(T, idxMinIPK)
	fmt.Println()

	// Menampilkan rata-rata IPK
	rataIPK := cariRataIPK(T, n)
	fmt.Printf("Rata-rata IPK: %.2f\n", rataIPK)
	fmt.Println()

	// Menghitung dan menampilkan jumlah wisudawan di atas rata-rata
	countAtasRata := countIPKDiAtasRata(T, n)
	fmt.Printf("Jumlah wisudawan dengan IPK di atas rata-rata: %d\n", countAtasRata)
}
