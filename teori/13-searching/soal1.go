package main

import "fmt"

// ALGORITMA PENCARIAN NILAI MINIMUM
// Fungsi minimum mencari elemen terkecil dalam array
// Parameter: T (array integer), n (jumlah elemen)
// Return: nilai minimum dari array

func minimum(T []int, n int) int {
	// Langkah 1: Inisialisasi min dengan elemen pertama (T[0])
	min := T[0]
	
	// Langkah 2: Loop dari elemen kedua (i=1) hingga elemen terakhir (i=n-1)
	for i := 1; i < n; i++ {
		// Langkah 3: Jika elemen saat ini (T[i]) lebih kecil dari min
		if T[i] < min {
			// Langkah 4: Update nilai min dengan elemen saat ini
			min = T[i]
		}
	}
	
	// Langkah 5: Kembalikan nilai minimum
	return min
}

// Fungsi alternatif: mencari INDEX elemen minimum (tidak hanya nilainya)
func indexMinimum(T []int, n int) int {
	minIdx := 0  // Index minimum dimulai dari 0
	
	for i := 1; i < n; i++ {
		if T[i] < T[minIdx] {
			minIdx = i  // Update index jika menemukan elemen lebih kecil
		}
	}
	
	return minIdx  // Return index elemen minimum
}

func main() {
	// Test Case 1: Array biasa
	arr1 := []int{15, 8, 23, 5, 42, 3, 19}
	n1 := len(arr1)
	
	fmt.Println("=== TEST CASE 1 ===")
	fmt.Printf("Array: %v\n", arr1)
	fmt.Printf("Jumlah elemen: %d\n", n1)
	
	minValue := minimum(arr1, n1)
	minIdx := indexMinimum(arr1, n1)
	
	fmt.Printf("Nilai minimum: %d\n", minValue)
	fmt.Printf("Index minimum: %d (elemen ke-%d)\n", minIdx, minIdx+1)
	fmt.Printf("Elemen pada index %d: %d\n\n", minIdx, arr1[minIdx])
	
	// Test Case 2: Array dengan angka negatif
	arr2 := []int{-5, 10, -15, 3, -2, 8}
	n2 := len(arr2)
	
	fmt.Println("=== TEST CASE 2 ===")
	fmt.Printf("Array: %v\n", arr2)
	fmt.Printf("Jumlah elemen: %d\n", n2)
	
	minValue2 := minimum(arr2, n2)
	minIdx2 := indexMinimum(arr2, n2)
	
	fmt.Printf("Nilai minimum: %d\n", minValue2)
	fmt.Printf("Index minimum: %d (elemen ke-%d)\n", minIdx2, minIdx2+1)
	fmt.Printf("Elemen pada index %d: %d\n\n", minIdx2, arr2[minIdx2])
	
	// Test Case 3: Array dengan satu elemen
	arr3 := []int{42}
	n3 := len(arr3)
	
	fmt.Println("=== TEST CASE 3 (Array Satu Elemen) ===")
	fmt.Printf("Array: %v\n", arr3)
	fmt.Printf("Jumlah elemen: %d\n", n3)
	
	minValue3 := minimum(arr3, n3)
	minIdx3 := indexMinimum(arr3, n3)
	
	fmt.Printf("Nilai minimum: %d\n", minValue3)
	fmt.Printf("Index minimum: %d\n\n", minIdx3)
	
	// Test Case 4: Array dengan nilai yang sama
	arr4 := []int{7, 2, 9, 2, 5, 2}
	n4 := len(arr4)
	
	fmt.Println("=== TEST CASE 4 (Nilai Minimum Muncul Berkali-kali) ===")
	fmt.Printf("Array: %v\n", arr4)
	fmt.Printf("Jumlah elemen: %d\n", n4)
	
	minValue4 := minimum(arr4, n4)
	minIdx4 := indexMinimum(arr4, n4)
	
	fmt.Printf("Nilai minimum: %d\n", minValue4)
	fmt.Printf("Index minimum pertama yang ditemukan: %d (elemen ke-%d)\n", minIdx4, minIdx4+1)
	fmt.Printf("Catatan: Minimum muncul di index 1, 3, dan 5, tapi fungsi mengembalikan index pertama\n")
}
