# Tugas Praktikum Mandiri Modul 13 - Find Min Max

Nama: Raihan Ahmad Rahmadhani
NIM: 109092600025

---

## Soal: Penonton Konser

Panitia sebuah konser sedang mengatur penonton yang akan masuk ke auditorium. Diberikan layout kursi sebagai berikut:

1. Pintu masuk berada di sebelah kiri bangunan. Kursi bernomor ganjil berada di sisi kiri, dekat pintu masuk.
2. Kursi bernomor genap berada di sisi kanan auditorium, dekat pintu keluar.

Agar tidak terjadi tabrakan, panitia memanggil satu penonton dari masing-masing sisi untuk masuk pertama kali, yaitu:
- penonton kursi ganjil dengan nomor kursi terkecil
- penonton kursi genap dengan nomor kursi terbesar

---

## Source Code

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	inputData(&T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	idxGanjil := idxGanjilMin(T, n)
	if idxGanjil != -1 {
		cetakPenonton(T[idxGanjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	idxGenap := idxGenapMax(T, n)
	if idxGenap != -1 {
		cetakPenonton(T[idxGenap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}

func inputData(T *arrPenonton, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}
}

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}
```

---

## Output Terminal

### Test Case 1: Campuran Kursi Ganjil dan Genap

```bash
mac@macs-MacBook-Pro-2 unguided % go run penonton.go << 'EOF'
5
101 Andi 7
102 Budi 2
103 Caca 9
104 Dodi 4
105 Euis 1
EOF
=== KURSI GANJIL (NOMOR TERKECIL) ===
ID: 105 | Nama: Euis | Kursi: 1
=== KURSI GENAP (NOMOR TERBESAR) ===
ID: 104 | Nama: Dodi | Kursi: 4
mac@macs-MacBook-Pro-2 unguided %
```

### Test Case 2: Hanya Kursi Genap

```bash
mac@macs-MacBook-Pro-2 unguided % go run penonton.go << 'EOF'
4
201 Rina 2
202 Sinta 10
203 Bayu 6
204 Fajar 8
EOF
=== KURSI GANJIL (NOMOR TERKECIL) ===
Tidak ada penonton kursi ganjil
=== KURSI GENAP (NOMOR TERBESAR) ===
ID: 202 | Nama: Sinta | Kursi: 10
mac@macs-MacBook-Pro-2 unguided %
```

### Test Case 3: Hanya Kursi Ganjil

```bash
mac@macs-MacBook-Pro-2 unguided % go run penonton.go << 'EOF'
3
301 Aldi 5
302 Bima 1
303 Tono 3
EOF
=== KURSI GANJIL (NOMOR TERKECIL) ===
ID: 302 | Nama: Bima | Kursi: 1
=== KURSI GENAP (NOMOR TERBESAR) ===
Tidak ada penonton kursi genap
mac@macs-MacBook-Pro-2 unguided %
```
