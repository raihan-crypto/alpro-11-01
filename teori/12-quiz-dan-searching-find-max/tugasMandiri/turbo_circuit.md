# Tugas Individu: Nilai Ekstrim — Turbo Circuit (Pekan 12)

## Kode Program (`turbo_circuit.go`)

```go
package main

import "fmt"

const NMAX = 100

type Pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

type arrPembalap [NMAX]Pembalap

func bacaData(A *arrPembalap, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nama, &A[i].waktuLap, &A[i].topSpeed, &A[i].pitStop, &A[i].poin)
	}
}

func cariTopSpeedEkstrim(A arrPembalap, n int) (string, string) {
	idxMax := 0
	idxMin := 0
	for i := 1; i < n; i++ {
		if A[i].topSpeed > A[idxMax].topSpeed {
			idxMax = i
		}
		if A[i].topSpeed < A[idxMin].topSpeed {
			idxMin = i
		}
	}
	return A[idxMax].nama, A[idxMin].nama
}

func cariWaktuLapTercepat(A arrPembalap, n int) Pembalap {
	idxMin := 0
	for i := 1; i < n; i++ {
		if A[i].waktuLap < A[idxMin].waktuLap {
			idxMin = i
		}
	}
	return A[idxMin]
}

func main() {
	var data arrPembalap
	var n int

	fmt.Scan(&n)
	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	if n > NMAX {
		n = NMAX
	}

	bacaData(&data, n)

	namaMaxSpeed, namaMinSpeed := cariTopSpeedEkstrim(data, n)
	tercepat := cariWaktuLapTercepat(data, n)

	fmt.Println(namaMaxSpeed)
	fmt.Println(namaMinSpeed)
	fmt.Printf("%s %.2f %d %d %d\n", tercepat.nama, tercepat.waktuLap, tercepat.topSpeed, tercepat.pitStop, tercepat.poin)
}
```

## Penjelasan Singkat
- **Tipe Bentukan & Array**: `Pembalap` menyimpan `nama`, `waktuLap`, `topSpeed`, `pitStop`, dan `poin`, lalu disimpan dalam array `arrPembalap [100]Pembalap`.
- **`cariTopSpeedEkstrim`**: Mencari indeks pembalap dengan `topSpeed` maksimum dan minimum menggunakan operator `>` dan `<` sehingga bila ada nilai sama, data yang muncul paling awal pada array tetap dipilih.
- **`cariWaktuLapTercepat`**: Mencari indeks pembalap dengan `waktuLap` tercepat (minimum) dan mengembalikan seluruh atribut pembalap tersebut.
- **Kasus `n == 0`**: Program langsung mencetak `Data kosong`.

## Output Pengujian

### Kasus 1
**Masukan:**
```text
4
Falconis 84.20 305 2 18
Vortexa 83.90 322 3 25
Nitrox 85.60 298 1 12
Zephyra 82.40 310 2 15
```

**Keluaran:**
```text
Vortexa
Nitrox
Zephyra 82.40 310 2 15
```

### Kasus 2
**Masukan:**
```text
3
Rexon 83.50 300 1 20
Skyra 83.50 315 2 22
Tornix 86.00 315 3 10
```

**Keluaran:**
```text
Skyra
Rexon
Rexon 83.50 300 1 20
```

### Kasus 3
**Masukan:**
```text
0
```

**Keluaran:**
```text
Data kosong
```
