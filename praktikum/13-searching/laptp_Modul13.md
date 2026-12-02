<div style="font-family: 'Times New Roman', serif;">

Nama : Raihan Ahmad Rahmadhani  
NIM   : 109092600025  

Tugas Pendahuluan 13

---

## 1. Pengertian dan Jenis-Jenis Searching

### Pengertian Searching

Searching (pencarian) adalah proses mencari elemen tertentu dalam suatu kumpulan data. Dalam array, searching bertujuan menemukan indeks atau eksistensi dari elemen yang dicari berdasarkan kriteria tertentu.

### Jenis-Jenis Searching

1. **Linear Search (Sequential Search)**
   - Mencari elemen dengan membandingkan satu per satu dari awal hingga akhir
   - Waktu kompleksitas: O(n)
   - Cocok untuk data kecil atau data yang belum terurut
   - Algoritma: Loop dari indeks 0 hingga n-1, bandingkan setiap elemen dengan target

2. **Binary Search**
   - Mencari elemen pada data yang sudah terurut dengan membagi data menjadi dua bagian
   - Waktu kompleksitas: O(log n)
   - Lebih efisien untuk data besar yang terurut
   - Algoritma: Bandingkan elemen tengah dengan target, kurangi rentang pencarian setengahnya

3. **Searching Khusus**
   - **Maximum Search**: Mencari elemen dengan nilai terbesar
   - **Minimum Search**: Mencari elemen dengan nilai terkecil
   - **Count Search**: Menghitung berapa banyak elemen yang memenuhi kriteria

### Perbedaan Linear Search vs Binary Search

| Aspek | Linear Search | Binary Search |
|-------|---------------|---------------|
| **Prasyarat** | Data bisa terurut atau tidak | Data harus terurut |
| **Kompleksitas** | O(n) | O(log n) |
| **Efisiensi** | Lebih lambat untuk data besar | Lebih cepat untuk data besar |
| **Implementasi** | Lebih sederhana | Lebih kompleks |
| **Kasus Terbaik** | O(1) jika elemen pertama | O(1) jika elemen tengah |
| **Kasus Terburuk** | O(n) jika elemen tidak ada | O(log n) |

---

## 2. Aplikasi Searching dalam Go

### Linear Search Implementation

```go
// Fungsi pencarian linear - mencari elemen dalam array
func linearSearch(arr []int, target int) int {
	for i := 0; i < len(arr); i++ {
		if arr[i] == target {
			return i  // Elemen ditemukan, return indeks
		}
	}
	return -1  // Elemen tidak ditemukan
}
```

### Maximum Search Implementation

```go
// Fungsi mencari elemen maksimum
func findMax(arr []int) int {
	maxIdx := 0
	for i := 1; i < len(arr); i++ {
		if arr[i] > arr[maxIdx] {
			maxIdx = i
		}
	}
	return maxIdx  // Return indeks elemen maksimum
}
```

### Searching pada Struct Array

```go
// Fungsi mencari peserta berdasarkan nomor
func cariByNomor(peserta []Peserta, nomor int) int {
	for i := 0; i < len(peserta); i++ {
		if peserta[i].nomor == nomor {
			return i  // Ditemukan
		}
	}
	return -1  // Tidak ditemukan
}
```

---

## 3. Kesimpulan

1. **Searching** adalah proses fundamental dalam pengolahan data untuk menemukan informasi spesifik
2. **Linear Search** mudah diimplementasikan dan cocok untuk data kecil atau tidak terurut
3. **Binary Search** lebih efisien untuk data besar yang terurut, mengurangi kompleksitas dari O(n) menjadi O(log n)
4. Memilih metode searching yang tepat bergantung pada ukuran data, kondisi data (terurut atau tidak), dan kebutuhan performa
5. Searching dapat dikombinasikan dengan searching spesifik seperti max/min search untuk berbagai keperluan

</div>
