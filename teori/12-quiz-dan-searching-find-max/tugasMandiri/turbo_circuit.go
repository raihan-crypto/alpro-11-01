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
