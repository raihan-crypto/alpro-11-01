# <h1 align="center">Laporan Praktikum Modul 13 - Searching (Pencarian)</h1>
<p align="center">Raihan Ahmad Rahmadhani - [109092600025]</p>

## Dasar Teori

### A. Pengertian Searching
Searching (pencarian) adalah proses mencari data atau elemen tertentu dalam sebuah kumpulan data. Dalam bahasa Go, searching merupakan operasi fundamental yang sering digunakan untuk menemukan lokasi atau keberadaan elemen dalam array, slice, atau struktur data lainnya. Efisiensi algoritma searching sangat penting untuk performa program, terutama ketika bekerja dengan data berukuran besar.

### B. Jenis-jenis Searching

#### 1. **Linear Search (Pencarian Linier)**
Linear search adalah algoritma paling sederhana yang mencari elemen dengan membandingkan satu per satu dari awal hingga akhir array. Waktu kompleksitas: O(n).

#### 2. **Binary Search (Pencarian Biner)**
Binary search hanya bekerja pada array yang sudah terurut. Algoritma ini membagi array menjadi dua bagian dan membandingkan elemen target dengan elemen tengah, kemudian menghilangkan setengah array yang tidak perlu. Waktu kompleksitas: O(log n).

#### 3. **Minimum Search**
Mencari nilai terkecil dalam array dengan membandingkan setiap elemen. Waktu kompleksitas: O(n).

#### 4. **Maximum Search**
Mencari nilai terbesar dalam array dengan membandingkan setiap elemen. Waktu kompleksitas: O(n).

#### 5. **Count Search**
Menghitung jumlah kemunculan nilai tertentu dalam array. Waktu kompleksitas: O(n).

### C. Kapan Menggunakan Searching
- **Linear Search**: Data kecil atau tidak terurut.
- **Binary Search**: Data besar dan sudah terurut; jauh lebih cepat dari linear search.
- **Minimum/Maximum Search**: Untuk menemukan nilai ekstrem dalam dataset.
- **Count Search**: Untuk menghitung frekuensi kemunculan elemen.

---

## Soal 1: Mencari Digit Puluhan Dari Sebuah Bilangan

### Deskripsi
Program ini menerima sebuah bilangan bulat dan mencari/mengekstrak digit puluhan dari bilangan tersebut. Jika bilangan kurang dari 10, program akan menampilkan pesan khusus.

### Source Code

```go
package main

import "fmt"

func extractTensDigit(n int) int {
	// Ambil digit puluhan dengan membagi 10 dan mod 10
	return (n / 10) % 10
}

func main() {
	var n int
	
	fmt.Print("Masukkan sebuah bilangan: ")
	fmt.Scan(&n)
	
	// Handle bilangan negatif
	n = abs(n)
	
	if n < 10 {
		fmt.Println("Bilangan harus minimal 2 digit!")
		return
	}
	
	digit := extractTensDigit(n)
	fmt.Printf("Digit puluhan dari %d adalah: %d\n", n, digit)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
```

### Input & Output

**Input 1:**
```
Masukkan sebuah bilangan: 2024
```

**Output 1:**
```
Digit puluhan dari 2024 adalah: 2
```

**Input 2:**
```
Masukkan sebuah bilangan: 756
```

**Output 2:**
```
Digit puluhan dari 756 adalah: 5
```

**Input 3:**
```
Masukkan sebuah bilangan: 8
```

**Output 3:**
```
Bilangan harus minimal 2 digit!
```

### Penjelasan
Program ini mengekstrak digit puluhan dengan cara membagi bilangan dengan 10 (menghilangkan digit satuan) lalu melakukan modulus 10 (mengambil digit paling kanan hasil pembagian, yaitu digit puluhan). Contohnya: 2024 ÷ 10 = 202, kemudian 202 % 10 = 2 (digit puluhannya adalah 2).

---

## Soal 2: Mencari Peserta Dengan Skor Tertinggi (Kompetisi Lomba)

### Deskripsi
Program ini menerima data peserta lomba berupa nama dan skor, kemudian mencari peserta dengan skor tertinggi menggunakan fungsi maximum search.

### Source Code

```go
package main

import (
	"fmt"
)

type Peserta struct {
	nama  string
	skor  int
}

func cariMaxSkor(peserta []Peserta) int {
	maxIdx := 0
	for i := 1; i < len(peserta); i++ {
		if peserta[i].skor > peserta[maxIdx].skor {
			maxIdx = i
		}
	}
	return maxIdx
}

func main() {
	var n int
	
	fmt.Print("Masukkan jumlah peserta: ")
	fmt.Scan(&n)
	fmt.Println()
	
	peserta := make([]Peserta, n)
	
	// Input data peserta
	for i := 0; i < n; i++ {
		fmt.Printf("Peserta %d\n", i+1)
		fmt.Print("  Nama: ")
		fmt.Scan(&peserta[i].nama)
		fmt.Print("  Skor: ")
		fmt.Scan(&peserta[i].skor)
	}
	
	// Cari peserta dengan skor tertinggi
	idxPemenang := cariMaxSkor(peserta)
	pemenang := peserta[idxPemenang]
	
	fmt.Println("\n=== HASIL LOMBA ===")
	fmt.Printf("Pemenang: %s dengan skor %d\n", pemenang.nama, pemenang.skor)
	
	// Tampilkan semua peserta terurut
	fmt.Println("\nDaftar Peserta:")
	for i, p := range peserta {
		fmt.Printf("%d. %s - Skor: %d\n", i+1, p.nama, p.skor)
	}
}
```

### Input & Output

**Input:**
```
Masukkan jumlah peserta: 3

Peserta 1
  Nama: Ani
  Skor: 85
Peserta 2
  Nama: Budi
  Skor: 92
Peserta 3
  Nama: Citra
  Skor: 78
```

**Output:**
```
=== HASIL LOMBA ===
Pemenang: Budi dengan skor 92

Daftar Peserta:
1. Ani - Skor: 85
2. Budi - Skor: 92
3. Citra - Skor: 78
```

### Penjelasan
Program ini menggunakan struct `Peserta` untuk menyimpan data nama dan skor. Fungsi `cariMaxSkor()` melakukan maximum search dengan membandingkan setiap skor peserta untuk menemukan indeks peserta dengan skor tertinggi. Algoritma ini berjalan dalam O(n) waktu kompleksitas karena harus membandingkan semua peserta. Pemenang kemudian ditampilkan bersama dengan daftar lengkap seluruh peserta.

---

## Kesimpulan

Searching adalah operasi krusial dalam pemrograman. Pemilihan algoritma searching yang tepat bergantung pada ukuran data, apakah data terurut atau tidak, dan kebutuhan performa. Untuk data kecil, linear search sudah cukup. Namun untuk data besar yang terurut, binary search memberikan performa jauh lebih baik dengan kompleksitas logaritmik. Minimum search, maximum search, dan count search berguna untuk analisis data dan menemukan karakteristik dataset tertentu.
