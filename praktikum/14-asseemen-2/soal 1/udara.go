package main

import "fmt"

const NMAX int = 20

type stasiun struct {
	kodeStasiun int
	lokasi      string
	totalAQI    int
	jmlBacaan   int
	rataAQI     float64
}

type tabStasiun [NMAX]stasiun

func inputData(T *tabStasiun, n int) {
	var i, nilai int
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].kodeStasiun, &T[i].lokasi)
		T[i].totalAQI = 0
		T[i].jmlBacaan = 0

		fmt.Scan(&nilai)
		for nilai != -1 {
			T[i].totalAQI = T[i].totalAQI + nilai
			T[i].jmlBacaan = T[i].jmlBacaan + 1
			fmt.Scan(&nilai)
		}

		if T[i].jmlBacaan > 0 {
			T[i].rataAQI = float64(T[i].totalAQI) / float64(T[i].jmlBacaan)
		} else {
			T[i].rataAQI = 0
		}
	}
}

func kategori(aqi float64) string {
	var hasil string
	if aqi >= 300 {
		hasil = "Berbahaya"
	} else if aqi >= 200 {
		hasil = "Sangat_Tidak_Sehat"
	} else if aqi >= 150 {
		hasil = "Tidak_Sehat"
	} else if aqi >= 100 {
		hasil = "Tidak_Sehat_Sensitif"
	} else if aqi >= 50 {
		hasil = "Sedang"
	} else {
		hasil = "Baik"
	}
	return hasil
}

func insertionSort(T *tabStasiun, n int) {
	var i, j int
	var temp stasiun

	for i = 1; i < n; i++ {
		temp = T[i]
		j = i - 1
		for j >= 0 && (T[j].rataAQI < temp.rataAQI || (T[j].rataAQI == temp.rataAQI && T[j].kodeStasiun > temp.kodeStasiun)) {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}

func cetakLaporan(T tabStasiun, n int) {
	var i int
	fmt.Println("Laporan Kualitas Udara Kota Bandung")
	for i = 0; i < n; i++ {
		fmt.Printf("%d. %d %s: AQI rata-rata %.2f (%s)\n", i+1, T[i].kodeStasiun, T[i].lokasi, T[i].rataAQI, kategori(T[i].rataAQI))
	}
}

func prosesQuery(T tabStasiun, n, q int) {
	var i, j, cari, idx int
	var ketemu bool

	fmt.Println("Hasil Pencarian")
	for i = 0; i < q; i++ {
		fmt.Scan(&cari)
		ketemu = false
		idx = -1
		j = 0
		for j < n && !ketemu {
			if T[j].kodeStasiun == cari {
				ketemu = true
				idx = j
			}
			j++
		}

		if ketemu {
			fmt.Printf("%d %s: Total AQI %d dari %d bacaan, Rata-rata %.2f (%s)\n",
				T[idx].kodeStasiun, T[idx].lokasi, T[idx].totalAQI, T[idx].jmlBacaan, T[idx].rataAQI, kategori(T[idx].rataAQI))
		} else {
			fmt.Printf("%d: Kode stasiun tidak ditemukan\n", cari)
		}
	}
}

func main() {
	var T tabStasiun
	var n, q int

	fmt.Scan(&n, &q)
	if n > NMAX {
		n = NMAX
	}

	inputData(&T, n)
	insertionSort(&T, n)
	cetakLaporan(T, n)
	prosesQuery(T, n, q)
}
