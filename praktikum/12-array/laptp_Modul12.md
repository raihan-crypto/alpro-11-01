# <h1 align="center">Laporan Tugas Pendahuluan Modul 12 - Array</h1>
<p align="center">Raihan Ahmad Rahmadhani - 109092600025</p>

## Dasar Teori

### A. Konsep Array pada Bahasa Pemrograman Go
Array adalah struktur data statis yang menyimpan sekumpulan elemen dengan tipe data yang sama secara berurutan di dalam memori. Pada bahasa pemrograman Go, ukuran array bersifat tetap (*fixed-size*) dan menjadi bagian dari tipe datanya, misalnya `type arrString [NMAX]string` atau `type applicants [NMAX]applicant`. Setiap elemen diakses menggunakan indeks bilangan bulat yang dimulai dari `0` hingga `n-1`.

### B. Array of Struct dan Pengiriman Parameter ke Subprogram

#### 1. Array of Struct (Tipe Bentukan)
Go memungkinkan pembuatan array yang elemennya berupa tipe bentukan (`struct`) untuk merepresentasikan entitas dengan beberapa atribut sekaligus. Contohnya pada soal `pelamar.go`, setiap pelamar direpresentasikan oleh struct `applicant` yang memiliki field `id`, `name`, `testGrade`, dan `testDuration`, lalu disimpan dalam array `applicants`.

#### 2. Pengiriman Array *By Value* vs *Pointer*
Secara default di Go, pengiriman array sebagai parameter fungsi atau prosedur dilakukan secara *by value* (seluruh isi array disalin). Oleh karena itu, apabila subprogram perlu mengubah isi array (parameter `in/out` seperti `bacaData`, `salinLolos`, `sisipData`, dan `hapusData`), parameter array harus dikirim menggunakan pointer (`*applicants` atau `*arrString`) dan dipanggil dengan operator alamat `&`.

#### 3. Operasi Penyisipan dan Penghapusan Elemen Array
Karena ukuran fisik array tetap, jumlah elemen aktif disimpan dalam variabel ukuran logis `n`:
- **Penyisipan (*Insertion*)** pada posisi ke-`p` (indeks `p-1`): elemen dari indeks `n-1` hingga `p-1` digeser satu posisi ke kanan (`A[i+1] = A[i]`), nilai baru dimasukkan ke `A[p-1]`, lalu `n` ditambah 1.
- **Penghapusan (*Deletion*)** pada posisi ke-`q` (indeks `q-1`): elemen dari indeks `q-1` hingga `n-2` digeser satu posisi ke kiri (`A[i] = A[i+1]`), lalu `n` dikurangi 1.

## Tugas Pendahuluan

### 1. pelamar.go

```go
package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id           string
	name         string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

// Procedure bacaData(in/out A : applicants, out n : integer)
func bacaData(A *applicants, n *int) {
	*n = 0
	var id, name string
	var grade float64
	var duration int

	for {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&name, &grade, &duration)
		if *n < NMAX {
			A[*n] = applicant{
				id:           id,
				name:         name,
				testGrade:    grade,
				testDuration: duration,
			}
			*n++
		}
	}
}

// Procedure cetakData(in A : applicants, in n : integer)
func cetakData(A applicants, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}
}

// Procedure salinLolos(in A : applicants, in n : integer, in batas : real,
//
//	in/out B : applicants, out m : integer)
func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

// Function rataDurasi(B : applicants, m : integer) -> real
func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0
	}
	var total int = 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var dataAwal, dataLolos applicants
	var n, m int
	var batas float64

	bacaData(&dataAwal, &n)
	fmt.Scan(&batas)

	fmt.Println("Data awal:")
	cetakData(dataAwal, n)

	salinLolos(dataAwal, n, batas, &dataLolos, &m)

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		cetakData(dataLolos, m)
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(dataLolos, m))
	}
}
```

##### Output
```text
Data awal:
A01 Budi 85.0 45
A02 Susi 90.0 50
A03 Andi 85.0 60
A04 Dedi 85.0 40
A05 Eka 70.0 30
Pelamar lolos (nilai >= 85.0):
A01 Budi 85.0 45
A02 Susi 90.0 50
A03 Andi 85.0 60
A04 Dedi 85.0 40
Jumlah pelamar lolos: 4
Rata-rata durasi: 48.75 menit
```

#### Deskripsi
Program `pelamar.go` mengimplementasikan pengelolaan data pelamar menggunakan array of struct `applicants` berkapasitas `NMAX = 100`. Program membaca data pelamar (`id`, `name`, `testGrade`, `testDuration`) hingga sentinel `"END"`, lalu membaca bilangan real `batas` kelulusan. Prosedur `salinLolos` menyalin setiap pelamar dengan `testGrade >= batas` ke array kedua `dataLolos` menggunakan parameter pointer (`*applicants` dan `*int`) dengan mempertahankan urutan kemunculan awal. Apabila terdapat pelamar yang lolos (`m > 0`), program menampilkan daftar pelamar lolos dengan format nilai 1 angka di belakang koma, jumlah pelamar lolos, dan rata-rata durasi pengerjaan (2 angka di belakang koma) melalui fungsi `rataDurasi`. Jika `m == 0`, program menampilkan `"Tidak ada pelamar yang lolos"`.

### 2. nama.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

// Procedure bacaData(in/out A : arrString, in n : integer)
func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrString, in n : integer)
func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%s.\n", A[i])
		} else {
			fmt.Printf("%s, ", A[i])
		}
	}
}

// Procedure sisipData(in/out A : arrString, in/out n : integer, in p : integer, in x : string)
func sisipData(A *arrString, n *int, p int, x string) {
	if *n < NMAX && p >= 1 && p <= *n+1 {
		for i := *n - 1; i >= p-1; i-- {
			A[i+1] = A[i]
		}
		A[p-1] = x
		*n++
	}
}

// Procedure hapusData(in/out A : arrString, in/out n : integer, in q : integer)
func hapusData(A *arrString, n *int, q int) {
	if *n > 0 && q >= 1 && q <= *n {
		for i := q - 1; i < *n-1; i++ {
			A[i] = A[i+1]
		}
		*n--
	}
}

func main() {
	var data arrString
	var n, p, q int
	var namaBaru string

	fmt.Scan(&n)
	if n >= 1 && n < NMAX {
		bacaData(&data, n)
		fmt.Scan(&p, &namaBaru)
		fmt.Scan(&q)

		fmt.Print("Data awal: ")
		cetakData(data, n)

		sisipData(&data, &n, p, namaBaru)
		fmt.Print("Setelah penyisipan: ")
		cetakData(data, n)

		hapusData(&data, &n, q)
		fmt.Print("Setelah penghapusan: ")
		cetakData(data, n)
	}
}
```

##### Output
```text
Data awal: Hana, Tara, Hata.
Setelah penyisipan: Hana, Rina, Tara, Hata.
Setelah penghapusan: Hana, Rina, Tara.
```

#### Deskripsi
Program `nama.go` mengimplementasikan operasi dasar penyisipan dan penghapusan elemen pada array string `arrString` berkapasitas `NMAX = 9999`. Setelah membaca `n` nama awal melalui `bacaData`, program membaca posisi sisip `p` beserta `namaBaru`, serta posisi hapus `q` (posisi dihitung mulai dari 1). Prosedur `sisipData` menggeser elemen mulai dari indeks `n-1` turun hingga `p-1` ke kanan, menempatkan `namaBaru` pada indeks `p-1`, dan menambah nilai `n`. Selanjutnya prosedur `hapusData` menghapus elemen pada indeks `q-1` dengan menggeser elemen di sebelah kanannya ke kiri dan mengurangi nilai `n`. Setiap tahapan dicetak oleh `cetakData` dalam satu baris dipisahkan koma dan diakhiri titik.

## Kesimpulan
Melalui pengerjaan Tugas Pendahuluan Modul 12 tentang Array pada bahasa Go, dapat disimpulkan bahwa:
1. Array berukuran tetap di Go sangat efektif digunakan bersama variabel ukuran logis `n` untuk mengelola kumpulan data homogen maupun terstruktur (*array of struct*).
2. Pengiriman array sebagai parameter `in/out` ke subprogram wajib menggunakan pointer agar perubahan data (seperti pembacaan, penyalinan, penyisipan, dan penghapusan) tersimpan pada array asli.
3. Operasi penyisipan dan penghapusan elemen pada posisi tertentu dapat dilakukan secara *in-place* dengan mekanisme pergeseran elemen ke kanan maupun ke kiri tanpa memerlukan array tambahan.
