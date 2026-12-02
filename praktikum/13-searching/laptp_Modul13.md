# <h1 align="center">Laporan Tugas Pendahuluan Modul 13 - Find Min Max</h1>
<p align="center">Raihan Ahmad Rahmadhani - 109092600025</p>

## Dasar Teori

### A. Pencarian Nilai Ekstrem (Find Min / Max) pada Array
Pencarian nilai ekstrem (*find minimum* dan *find maximum*) adalah algoritma pencarian sekuensial untuk menemukan elemen terbesar atau terkecil di dalam sebuah array tanpa perlu mengurutkan data terlebih dahulu. Algoritma ini bekerja dengan menginisialisasi indeks ekstrem awal ke `0`, kemudian menelusuri elemen mulai dari indeks `1` hingga `n-1` dan memperbarui indeks ekstrem setiap kali ditemukan elemen yang memenuhi kriteria perbandingan.

### B. Pencarian Ekstrem dengan Kriteria Ganda (*Tie-Breaker*)

#### 1. Ekstraksi Digit Puluhan
Untuk menentukan digit puluhan (digit kedua dari kanan) dari suatu bilangan bulat positif `x`, digunakan operasi pembagian bulat dan modulo: `(x / 10) % 10`. Contohnya, `puluhan(1923)` menghasilkan `(1923 / 10) % 10 = 192 % 10 = 2`.

#### 2. Penanganan Nilai Sama (*Tie-Breaker*)
Pada kasus nyata, sering dijumpai lebih dari satu elemen dengan nilai kunci utama yang sama. Oleh karena itu diperlukan kondisi pembanding kedua (*tie-breaker*):
- Pada `digitpuluhan.go`: jika digit puluhan terbesar sama, dipilih bilangan dengan nilai paling besar (`A[i] > A[idx]`); jika digit puluhan terkecil sama, dipilih bilangan dengan nilai paling kecil (`A[i] < A[idx]`).
- Pada `lomba.go`: untuk peserta terbaik, jika `nilai` sama, dipilih `durasi` paling cepat (`T[i].durasi < T[idx].durasi`); untuk peserta nilai terendah, jika `nilai` sama, dipilih `durasi` paling lama (`T[i].durasi > T[idx].durasi`).

## Tugas Pendahuluan

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

// Function puluhan(x : integer) -> integer
// Mengembalikan digit puluhan dari x, contoh: puluhan(1923) = 2
func puluhan(x int) int {
	return (x / 10) % 10
}

// Function idxPuluhanMax(A : arrInt, n : integer) -> integer
func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pCur := puluhan(A[i])
		pMax := puluhan(A[idx])
		if pCur > pMax || (pCur == pMax && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

// Function idxPuluhanMin(A : arrInt, n : integer) -> integer
func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pCur := puluhan(A[i])
		pMin := puluhan(A[idx])
		if pCur < pMin || (pCur == pMin && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var data arrInt
	var n int

	fmt.Scan(&n)
	if n >= 1 && n <= 100 {
		for i := 0; i < n; i++ {
			fmt.Scan(&data[i])
		}

		iMax := idxPuluhanMax(data, n)
		iMin := idxPuluhanMin(data, n)

		fmt.Printf("Digit puluhan terbesar: %d\n", data[iMax])
		fmt.Printf("Digit puluhan terkecil: %d\n", data[iMin])
	}
}
```

##### Output
```text
Digit puluhan terbesar: 487
Digit puluhan terkecil: 912
```

#### Deskripsi
Program `digitpuluhan.go` membaca `N` buah bilangan bulat positif (`1 <= N <= 100`) ke dalam array `arrInt`. Fungsi `puluhan(x)` mengekstrak digit kedua dari kanan menggunakan `(x / 10) % 10`. Selanjutnya, fungsi `idxPuluhanMax` menelusuri array secara sekuensial untuk mencari indeks bilangan dengan digit puluhan terbesar (dengan *tie-breaker* nilai bilangan paling besar jika digit puluhannya sama), sedangkan `idxPuluhanMin` mencari indeks bilangan dengan digit puluhan terkecil (dengan *tie-breaker* nilai bilangan paling kecil). Program kemudian menampilkan kedua bilangan hasil pencarian.

### 2. lomba.go

```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id     string
	nama   string
	nilai  int
	durasi int
}

type TabPeserta [NMAX]Peserta

// Function idxTerbaik(T : TabPeserta, n : integer) -> integer
func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

// Function idxTerendah(T : TabPeserta, n : integer) -> integer
func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

// Function diAtasRata(T : TabPeserta, n : integer) -> integer
func diAtasRata(T TabPeserta, n int) int {
	var total int = 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	if n >= 1 && n <= NMAX {
		for i := 0; i < n; i++ {
			fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
		}

		iBest := idxTerbaik(T, n)
		iLow := idxTerendah(T, n)
		jumlahAtasRata := diAtasRata(T, n)

		fmt.Println("Peserta terbaik:")
		fmt.Printf("%s %s %d %d\n", T[iBest].id, T[iBest].nama, T[iBest].nilai, T[iBest].durasi)

		fmt.Println("Peserta dengan nilai terendah:")
		fmt.Printf("%s %s %d %d\n", T[iLow].id, T[iLow].nama, T[iLow].nilai, T[iLow].durasi)

		fmt.Println("Jumlah peserta di atas rata-rata:")
		fmt.Println(jumlahAtasRata)
	}
}
```

##### Output
```text
Peserta terbaik:
A03 Raka 90 45
Peserta dengan nilai terendah:
A04 Dini 70 60
Jumlah peserta di atas rata-rata:
4
```

#### Deskripsi
Program `lomba.go` mengelola data peserta lomba coding menggunakan array of struct `TabPeserta` (`NMAX = 100`) tanpa melakukan pengurutan data. Setelah membaca `N` data peserta (`id`, `nama`, `nilai`, `durasi`), program memanggil tiga fungsi:
1. `idxTerbaik`: mencari indeks peserta dengan `nilai` tertinggi; jika ada nilai yang sama, memilih peserta dengan `durasi` paling cepat (`<`).
2. `idxTerendah`: mencari indeks peserta dengan `nilai` terendah; jika ada nilai yang sama, memilih peserta dengan `durasi` paling lama (`>`).
3. `diAtasRata`: menghitung rata-rata nilai seluruh peserta menggunakan tipe `float64`, lalu menghitung banyaknya peserta yang memiliki nilai ketat di atas rata-rata (`float64(T[i].nilai) > rata`).

## Kesimpulan
Melalui pengerjaan Tugas Pendahuluan Modul 13 tentang *Find Min Max* pada bahasa Go, dapat disimpulkan bahwa:
1. Pencarian nilai maksimum dan minimum secara sekuensial dengan kompleksitas waktu `O(n)` dapat menyelesaikan penentuan data ekstrem secara efisien tanpa perlu mengurutkan array.
2. Penambahan kondisi *tie-breaker* pada percabangan perbandingan memungkinkan pemilihan elemen ekstrem yang deterministik ketika terdapat lebih dari satu data dengan nilai kunci utama yang sama.
3. Penggunaan tipe bentukan (`struct`) dalam array mempermudah pengolahan multikriteria (seperti `nilai` dan `durasi`) sekaligus perhitungan statistik seperti jumlah data di atas rata-rata.
