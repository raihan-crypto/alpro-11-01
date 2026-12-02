# <h1 align="center">Laporan Praktikum Modul 12 - Array</h1>
<p align="center">Raihan Ahmad Rahmadhani - 109092600025</p>

## Dasar Teori

### A. Pengertian Array pada Bahasa Pemrograman Go
Array merupakan struktur data bertipe homogen yang menyimpan sejumlah elemen dengan tipe data yang sama secara berurutan di dalam memori. Pada bahasa pemrograman Go, kapasitas array harus didefinisikan secara tetap (*fixed-size*) saat deklarasi, misalnya `type arrReal [NMAX]float64` atau `type books [NMAX]book`. Indeks array dimulai dari `0` sampai `n-1`, di mana `n` menyatakan banyaknya data aktif yang tersimpan.

### B. Pengolahan Array Menggunakan Subprogram

#### 1. Parameter Array *By Value* dan *Pointer*
Saat array dilewatkan ke fungsi atau prosedur di Go, nilai array disalin (*pass by value*). Untuk operasi baca saja seperti mencetak data (`cetakData`), mencari nilai maksimum/minimum (`cariMaksMin`), atau menghitung agregasi (`rataRata`, `totalPinjam`, `idxFavorit`), parameter dapat dikirim secara *by value*. Sebaliknya, untuk operasi yang memodifikasi isi array seperti `bacaData`, `balikData`, dan `hapusBuku`, parameter array harus dikirim sebagai pointer (`*arrReal`, `*books`) agar perubahan berlaku pada array asli.

#### 2. Operasi Dasar pada Array
- **Pencarian Nilai Ekstrem (Maksimum & Minimum)**: Dilakukan dengan inisialisasi indeks ekstrem ke `0`, lalu membandingkan elemen `1..n-1` menggunakan operator `>` dan `<` (bukan `>=`/`<=`) sehingga bila terdapat nilai sama, indeks pertama tetap dipertahankan.
- **Pembalikan Urutan Elemen (*In-Place Reverse*)**: Dilakukan tanpa array bantuan dengan menukar elemen pasangan `A[i]` dan `A[n-1-i]` untuk `i = 0` hingga `n/2 - 1`.
- **Penghapusan Bersyarat pada Array of Struct**: Elemen yang tidak memenuhi syarat dihapus dengan menggeser seluruh elemen setelahnya ke kiri dan mengurangi ukuran logis `n`, sambil menjaga urutan relatif elemen yang tersisa.

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```

##### Output
```text
Data awal: 120.5, 85.0, 200.3.
Tertinggi: 200.3 (data ke-3)
Terendah: 85.0 (data ke-2)
Rata-rata: 135.27
Data setelah dibalik: 200.3, 85.0, 120.5.
```

#### Deskripsi
Pada sesi praktikum terbimbing (*guided*), diimplementasikan program `curah.go` untuk mengolah `N` data curah hujan bulanan (mm) dalam array `arrReal` berkapasitas `NMAX = 9999`. Program dibagi menjadi lima subprogram sesuai spesifikasi modul:
1. `bacaData` membaca `n` bilangan real ke dalam array melalui pointer `*arrReal`.
2. `cetakData` menampilkan elemen array dengan format 1 angka di belakang koma, dipisahkan koma, dan diakhiri titik.
3. `cariMaksMin` mencari indeks curah hujan tertinggi dan terendah (`iMaks`, `iMin`) dengan mempertahankan indeks pertama apabila terdapat nilai sama, lalu dicetak posisinya mulai dari 1 (`iMaks+1`, `iMin+1`).
4. `rataRata` menghitung rata-rata seluruh curah hujan dan menampilkannya dengan 2 angka di belakang koma.
5. `balikData` membalik urutan elemen array secara *in-place* tanpa array bantuan melalui pertukaran simetris menggunakan pointer `*arrReal`.

## Unguided

### 1. perpustakaan

```go
package main

import "fmt"

const NMAX = 100

type book struct {
	code     string
	title    string
	borrowed int
	pages    int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	*n = 0
	var code, title string
	var borrowed, pages int

	for {
		fmt.Scan(&code)
		if code == "SELESAI" {
			break
		}
		fmt.Scan(&title, &borrowed, &pages)
		T[*n].code = code
		T[*n].title = title
		T[*n].borrowed = borrowed
		T[*n].pages = pages
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	var i, j int
	i = 0
	for i < *n {
		if T[i].borrowed < x {
			// Geser elemen ke kiri
			for j = i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	if n == 0 {
		return -1
	}

	maxBorrowed := T[0].borrowed
	maxPages := T[0].pages
	idxMax := 0

	for i := 1; i < n; i++ {
		if T[i].borrowed > maxBorrowed {
			maxBorrowed = T[i].borrowed
			maxPages = T[i].pages
			idxMax = i
		} else if T[i].borrowed == maxBorrowed && T[i].pages < maxPages {
			maxPages = T[i].pages
			idxMax = i
		}
	}

	return idxMax
}

func main() {
	var T books
	var n int
	var x int

	fmt.Println("Data awal:")
	bacaData(&T, &n)
	cetakData(T, n)

	fmt.Scan(&x)

	hapusBuku(&T, &n, x)

	fmt.Printf("\nData setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	cetakData(T, n)

	total := totalPinjam(T, n)
	fmt.Printf("\nTotal peminjaman: %d\n", total)

	idxFav := idxFavorit(T, n)
	fmt.Printf("Buku paling sering dipinjam:\n")
	fmt.Printf("%s %s %d %d\n", T[idxFav].code, T[idxFav].title, T[idxFav].borrowed, T[idxFav].pages)
}
```

##### Output
```text
Data awal:
B01 LaskarPelangi 25 320
B02 Naruto 40 180
B03 OnePiece 40 150
B04 Dilan 10 210

Data setelah penghapusan (peminjaman >= 20):
B01 LaskarPelangi 25 320
B02 Naruto 40 180
B03 OnePiece 40 150

Total peminjaman: 105
Buku paling sering dipinjam:
B03 OnePiece 40 150
```

#### Deskripsi
Pada sesi praktikum mandiri (*unguided*), diimplementasikan program `perpustakaan.go` untuk merapikan data koleksi buku menggunakan array of struct `books` (`NMAX = 100`) dengan tipe `book` (`code`, `title`, `borrowed`, `pages`). Program membaca data buku hingga sentinel `"SELESAI"`, mencetak data awal, lalu membaca batas minimum peminjaman `x`. Prosedur `hapusBuku` menghapus seluruh buku dengan `borrowed < x` secara *in-place* dengan menggeser elemen di kanannya ke kiri tanpa menaikkan indeks `i` saat penghapusan terjadi agar elemen yang bergeser tetap diperiksa. Jika seluruh buku terhapus (`n == 0`), program mencetak `"Tidak ada buku tersisa"` dan berhenti. Jika masih ada buku tersisa, program menampilkan daftar buku tersisa, menghitung total peminjaman melalui `totalPinjam`, dan menentukan buku paling sering dipinjam melalui `idxFavorit` (dengan aturan *tie-breaker* memilih jumlah halaman lebih sedikit apabila jumlah peminjaman tertinggi sama).

## Kesimpulan
Berdasarkan hasil praktikum Modul 12 mengenai Array pada bahasa Go, dapat disimpulkan bahwa:
1. Penggunaan array berukuran tetap yang dipadukan dengan subprogram terstruktur memudahkan pemrosesan data numerik (`curah.go`) maupun data bertipe bentukan (`perpustakaan.go`).
2. Parameter pointer (`*arrReal`, `*books`, `*int`) sangat penting saat subprogram perlu memodifikasi isi array atau ukuran logis `n`, seperti pada proses input data, pembalikan urutan *in-place*, dan penghapusan elemen dengan pergeseran ke kiri.
3. Penentuan kondisi perbandingan yang tepat (seperti `>` / `<` untuk menjaga indeks pertama pada `cariMaksMin` dan *tie-breaker* halaman lebih sedikit pada `idxFavorit`) menjamin keluaran program sesuai dengan seluruh kasus uji pada modul.
