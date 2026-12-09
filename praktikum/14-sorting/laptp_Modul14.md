# <h1 align="center">Laporan Tugas Pendahuluan Modul 14 - Searching dan Sorting</h1>
<p align="center">Raihan Ahmad Rahmadhani - 109092600025</p>

## Dasar Teori

### A. Pengurutan Data (*Sorting*)
*Sorting* adalah cara untuk mengurutkan data di dalam `array` supaya rapi, misalnya dari yang paling kecil ke paling besar (*ascending*) atau dari yang paling besar ke paling kecil (*descending*). Di modul ini ada dua cara mengurutkan yang dipelajari:

#### 1. Insertion Sort Modifikasi
*Insertion Sort* bekerja seperti mengurutkan kartu di tangan. Kita mengambil satu data lalu membandingkannya dengan data-data di sebelah kirinya. Jika data di sebelah kiri lebih besar, data tersebut digeser ke kanan supaya data baru bisa masuk ke posisi yang pas. Pada soal kali ini, yang dibandingkan bukan langsung angkanya, tapi **digit puluhannya** dulu. Kalau digit puluhannya kebetulan sama, baru kita bandingkan nilai angkanya secara *ascending*.

#### 2. Selection Sort
*Selection Sort* bekerja dengan cara mencari data yang paling besar (atau paling kecil) dari sisa `array` yang belum urut, lalu menukarnya dengan data di posisi paling depan pada bagian yang belum urut itu. Di soal lomba, kita mencari peserta dengan `nilai` paling tinggi (*descending*), dan kalau nilainya sama, kita pilih yang `durasi` pengerjaannya paling cepat (*ascending*).

### B. Pencarian Data (*Sequential Search*)
*Sequential Search* adalah cara mencari data dengan mengecek isi `array` satu per satu dari indeks ke-`0` sampai selesai (`n-1`). Cara ini bisa dipakai untuk menampilkan semua data yang cocok (seperti mencari semua angka yang digit puluhannya sama dengan `d`), atau untuk mencari posisi/indeks data tertentu berdasarkan `id` peserta (kalau tidak ketemu, fungsinya mengembalikan `-1`).

## Tugas Pendahuluan

### 1. digitPuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		key := A[i]
		pKey := puluhan(key)
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > pKey || (puluhan(A[j]) == pKey && A[j] > key)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ketemu := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var data arrInt
	var n, d int

	fmt.Scan(&n)
	if n >= 1 && n <= 100 {
		for i := 0; i < n; i++ {
			fmt.Scan(&data[i])
		}
		fmt.Scan(&d)

		insertionSortPuluhan(&data, n)

		fmt.Print("Data setelah sorting: ")
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Print(data[i])
		}
		fmt.Println()

		fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
		cariPuluhan(data, n, d)
	}
}
```

##### Output
```text
Data setelah sorting: 912 145 251 364 278 487
Bilangan dengan digit puluhan 4: 145
```

#### Deskripsi
Di program `digitPuluhan.go`, pertama kita membaca banyaknya data `n` dan isi angkanya ke dalam `array` `data`, lalu membaca digit `d` yang mau dicari. Untuk mengambil digit puluhan (angka kedua dari kanan), kita pakai fungsi `puluhan(x)` dengan rumus `(x / 10) % 10`. Setelah itu, prosedur `insertionSortPuluhan` mengurutkan isi `array` pakai *pointer* `*arrInt` supaya urutan aslinya ikut berubah. Kalau ada dua angka yang digit puluhannya sama, yang nilainya lebih kecil ditaruh lebih dulu. Terakhir, prosedur `cariPuluhan` mengecek satu per satu isi `array` yang sudah urut; kalau ketemu yang digit puluhannya sama dengan `d` langsung dicetak, tapi kalau sampai akhir tidak ada yang cocok, program mencetak `"tidak ada"`.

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

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idxBest := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idxBest].nilai || (T[j].nilai == T[idxBest].nilai && T[j].durasi < T[idxBest].durasi) {
				idxBest = j
			}
		}
		if idxBest != i {
			T[i], T[idxBest] = T[idxBest], T[i]
		}
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var targetID string

	fmt.Scan(&n)
	if n >= 1 && n <= NMAX {
		for i := 0; i < n; i++ {
			fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
		}
		fmt.Scan(&targetID)

		selectionSortPeserta(&T, n)

		fmt.Println("Data setelah diurutkan:")
		for i := 0; i < n; i++ {
			fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
		}

		idx := cariID(T, n, targetID)
		if idx != -1 {
			fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
		} else {
			fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", targetID)
		}
	}
}
```

##### Output
```text
Data setelah diurutkan:
A03 Raka 90 45
A01 Budi 90 50
A05 Fajar 88 55
A02 Sinta 85 40
A04 Dini 70 60
Peserta A05 (Fajar) berada di peringkat ke-3
```

#### Deskripsi
Di program `lomba.go`, data peserta disimpan pakai `struct` `Peserta` yang berisi `id`, `nama`, `nilai`, dan `durasi`, lalu dimasukkan ke dalam `array` `TabPeserta`. Prosedur `selectionSortPeserta` mengurutkan peserta dengan metode *Selection Sort* menggunakan *pointer* `*TabPeserta` dari `nilai` yang paling tinggi ke rendah. Kalau ada peserta yang nilainya sama, program membandingkan `durasi` yang lebih kecil (lebih cepat) untuk ditaruh di depan. Setelah semua data urut dan dicetak, fungsi `cariID` mencari `targetID` dengan *Sequential Search*. Kalau ketemu (`idx != -1`), peringkatnya adalah `idx + 1` karena indeks `array` dimulai dari `0`. Kalau tidak ketemu, program menampilkan pesan bahwa ID tidak ditemukan.

## Kesimpulan
Dari pengerjaan Tugas Pendahuluan Modul 14 tentang *Searching* dan *Sorting* ini, saya jadi paham beberapa hal:
1. *Insertion Sort* dan *Selection Sort* bisa diatur syarat perbandingannya sesuai kebutuhan soal, misalnya membandingkan digit puluhan dulu atau membandingkan `durasi` kalau `nilai` peserta sama.
2. Saat mengirim `array` ke prosedur yang tugasnya mengurutkan data, kita harus pakai *pointer* (`*arrInt` atau `*TabPeserta`) supaya perubahan urutan datanya tersimpan di `array` asli.
3. *Sequential Search* berguna untuk mencari data di dalam `array` setelah diurutkan, baik untuk menampilkan semua angka yang cocok maupun mencari peringkat peserta berdasarkan `id`.
