package main

import (
	"fmt"
	"time"
)

// ============ LINEAR SEARCH ============
// Mencari elemen spesifik dalam array
func linearSearch(T []int, target int) int {
	for i := 0; i < len(T); i++ {
		if T[i] == target {
			return i  // Ditemukan
		}
	}
	return -1  // Tidak ditemukan
}

// ============ BINARY SEARCH ============
// Mencari elemen dalam array yang SUDAH TERURUT
func binarySearch(T []int, target int) int {
	left := 0
	right := len(T) - 1

	for left <= right {
		mid := (left + right) / 2

		if T[mid] == target {
			return mid  // Ditemukan di tengah
		} else if T[mid] < target {
			left = mid + 1  // Cari di sebelah kanan
		} else {
			right = mid - 1  // Cari di sebelah kiri
		}
	}
	return -1  // Tidak ditemukan
}

// ============ MINIMUM SEARCH ============
// Mencari nilai terkecil dan mengembalikan nilainya
func minimumValue(T []int) int {
	min := T[0]
	for i := 1; i < len(T); i++ {
		if T[i] < min {
			min = T[i]
		}
	}
	return min
}

// ============ MAXIMUM SEARCH ============
// Mencari nilai terbesar dan mengembalikan nilainya
func maximumValue(T []int) int {
	max := T[0]
	for i := 1; i < len(T); i++ {
		if T[i] > max {
			max = T[i]
		}
	}
	return max
}

// ============ COUNT SEARCH ============
// Menghitung berapa banyak elemen yang memenuhi kriteria
func countSearch(T []int, target int) int {
	count := 0
	for i := 0; i < len(T); i++ {
		if T[i] == target {
			count++
		}
	}
	return count
}

// ============ INDEX MINIMUM SEARCH ============
// Mencari nilai terkecil dan mengembalikan INDEX-nya
func indexMinimumSearch(T []int) int {
	minIdx := 0
	for i := 1; i < len(T); i++ {
		if T[i] < T[minIdx] {
			minIdx = i
		}
	}
	return minIdx
}

// ============ INDEX MAXIMUM SEARCH ============
// Mencari nilai terbesar dan mengembalikan INDEX-nya
func indexMaximumSearch(T []int) int {
	maxIdx := 0
	for i := 1; i < len(T); i++ {
		if T[i] > T[maxIdx] {
			maxIdx = i
		}
	}
	return maxIdx
}

func main() {
	arr := []int{15, 8, 23, 5, 42, 3, 19, 11, 2, 35}
	arrSorted := []int{2, 3, 5, 8, 11, 15, 19, 23, 35, 42}  // Array yang sudah terurut

	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║          DEMONSTRASI BERBAGAI JENIS SEARCHING             ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝\n")

	// ========== 1. LINEAR SEARCH ==========
	fmt.Println("1️⃣  LINEAR SEARCH (Sequential Search)")
	fmt.Println(repeatString("─", 55))
	fmt.Printf("Array: %v\n", arr)
	target := 23
	result := linearSearch(arr, target)
	fmt.Printf("Mencari elemen %d: ", target)
	if result != -1 {
		fmt.Printf("DITEMUKAN di index %d\n", result)
	} else {
		fmt.Printf("TIDAK DITEMUKAN\n")
	}
	fmt.Printf("Waktu: O(n) | Prasyarat: Tidak perlu terurut\n\n")

	// ========== 2. BINARY SEARCH ==========
	fmt.Println("2️⃣  BINARY SEARCH (Pencarian Biner)")
	fmt.Println(repeatString("─", 55))
	fmt.Printf("Array (TERURUT): %v\n", arrSorted)
	target = 19
	result = binarySearch(arrSorted, target)
	fmt.Printf("Mencari elemen %d: ", target)
	if result != -1 {
		fmt.Printf("DITEMUKAN di index %d\n", result)
	} else {
		fmt.Printf("TIDAK DITEMUKAN\n")
	}
	fmt.Printf("Waktu: O(log n) | Prasyarat: HARUS terurut\n\n")

	// ========== 3. MINIMUM SEARCH ==========
	fmt.Println("3️⃣  MINIMUM SEARCH (Mencari Nilai Terkecil)")
	fmt.Println(repeatString("─", 55))
	fmt.Printf("Array: %v\n", arr)
	minVal := minimumValue(arr)
	minIdx := indexMinimumSearch(arr)
	fmt.Printf("Nilai minimum: %d\n", minVal)
	fmt.Printf("Ditemukan di index: %d\n", minIdx)
	fmt.Printf("Waktu: O(n) | Prasyarat: Tidak perlu terurut\n\n")

	// ========== 4. MAXIMUM SEARCH ==========
	fmt.Println("4️⃣  MAXIMUM SEARCH (Mencari Nilai Terbesar)")
	fmt.Println(repeatString("─", 55))
	fmt.Printf("Array: %v\n", arr)
	maxVal := maximumValue(arr)
	maxIdx := indexMaximumSearch(arr)
	fmt.Printf("Nilai maksimum: %d\n", maxVal)
	fmt.Printf("Ditemukan di index: %d\n", maxIdx)
	fmt.Printf("Waktu: O(n) | Prasyarat: Tidak perlu terurut\n\n")

	// ========== 5. COUNT SEARCH ==========
	fmt.Println("5️⃣  COUNT SEARCH (Menghitung Kemunculan)")
	fmt.Println(repeatString("─", 55))
	arr2 := []int{5, 3, 5, 7, 5, 2, 5, 9}
	fmt.Printf("Array: %v\n", arr2)
	target = 5
	count := countSearch(arr2, target)
	fmt.Printf("Elemen %d muncul sebanyak: %d kali\n", target, count)
	fmt.Printf("Waktu: O(n) | Prasyarat: Tidak perlu terurut\n\n")

	// ========== PERBANDINGAN TABEL ==========
	fmt.Println("📊 TABEL PERBANDINGAN SEMUA JENIS SEARCHING")
	fmt.Println("╔═══════════════════╦═══════════════╦═══════════════╦════════════════════╗")
	fmt.Println("║ Jenis Search      ║ Kompleksitas  ║ Prasyarat     ║ Gunakan Jika       ║")
	fmt.Println("╠═══════════════════╬═══════════════╬═══════════════╬════════════════════╣")
	fmt.Println("║ Linear Search     ║ O(n)          ║ Sembarang     ║ Data kecil/random  ║")
	fmt.Println("║ Binary Search     ║ O(log n)      ║ Terurut       ║ Data besar/terurut ║")
	fmt.Println("║ Minimum Search    ║ O(n)          ║ Sembarang     ║ Cari nilai terkecil║")
	fmt.Println("║ Maximum Search    ║ O(n)          ║ Sembarang     ║ Cari nilai terbesar║")
	fmt.Println("║ Count Search      ║ O(n)          ║ Sembarang     ║ Hitung kemunculan  ║")
	fmt.Println("╚═══════════════════╩═══════════════╩═══════════════╩════════════════════╝\n")

	// ========== PERFORMANCE TEST ==========
	fmt.Println("⚡ PERFORMANCE TEST (Array 1 juta elemen)")
	fmt.Println(repeatString("─", 55))
	largeArr := make([]int, 1000000)
	for i := 0; i < len(largeArr); i++ {
		largeArr[i] = i
	}

	// Test Linear Search
	start := time.Now()
	linearSearch(largeArr, 500000)
	linearTime := time.Since(start)
	fmt.Printf("Linear Search:    %v\n", linearTime)

	// Test Minimum Search
	start = time.Now()
	minimumValue(largeArr)
	minTime := time.Since(start)
	fmt.Printf("Minimum Search:   %v\n", minTime)

	// Test Maximum Search
	start = time.Now()
	maximumValue(largeArr)
	maxTime := time.Since(start)
	fmt.Printf("Maximum Search:   %v\n", maxTime)

	// Test Binary Search
	start = time.Now()
	binarySearch(largeArr, 500000)
	binTime := time.Since(start)
	fmt.Printf("Binary Search:    %v (JAUH lebih cepat!)\n\n", binTime)

	fmt.Println("💡 KESIMPULAN:")
	fmt.Println(repeatString("─", 55))
	fmt.Println("✓ Linear Search cocok untuk data kecil")
	fmt.Println("✓ Binary Search jauh lebih cepat untuk data besar (jika terurut)")
	fmt.Println("✓ Min/Max Search selalu O(n), tidak bisa dioptimasi lebih")
	fmt.Println("✓ Pilih searching method berdasarkan kebutuhan dan kondisi data")
}

// Helper function untuk repeat string
func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
