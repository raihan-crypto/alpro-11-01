<div style="font-family: 'Times New Roman', serif;">

Nama : Raihan Ahmad Rahmadhani  
NIM   : 109092600025  

Tugas Individu 11

---

## SOAL DAN PEMBAHASAN

### 1. Denom Uang

**Source Code:**
```go
package main

import "fmt"

func pecahUang(uang int, k10, k2, k1 *int) {
	*k10 = uang / 10000
	uang = uang % 10000
	*k2 = uang / 2000
	uang = uang % 2000
	*k1 = uang / 1000
}

func main() {
	var uang int
	fmt.Scan(&uang)

	var k10, k2, k1 int
	pecahUang(uang, &k10, &k2, &k1)

	fmt.Printf("%d lembar 10000\n", k10)
	fmt.Printf("%d lembar 2000\n", k2)
	fmt.Printf("%d lembar 1000\n", k1)
}
```

**Input & Output:**
```
Input: 6000
Output:
0 lembar 10000
3 lembar 2000
0 lembar 1000

Input: 77000
Output:
7 lembar 10000
3 lembar 2000
1 lembar 1000
```

**Penjelasan:** Prosedur membagi nominal uang secara berurutan menjadi denom 10000, 2000, dan 1000 menggunakan operasi bagi dan modulo. Hasil disimpan di alamat yang ditunjuk pointer.

---

### 2. Temperatur

**Source Code:**
```go
package main

import "fmt"

func konversiTemperatur(celsius float64, reaumur, fahrenheit, kelvin *float64) {
	*reaumur = celsius * 4 / 5
	*fahrenheit = (celsius * 9 / 5) + 32
	*kelvin = celsius + 273.15
}

func main() {
	var celsius float64
	fmt.Scan(&celsius)

	var reaumur, fahrenheit, kelvin float64
	konversiTemperatur(celsius, &reaumur, &fahrenheit, &kelvin)

	fmt.Printf("%.0fR %.0fF %.2fK\n", reaumur, fahrenheit, kelvin)
}
```

**Input & Output:**
```
Input: 25
Output: 20R 77F 298.15K

Input: 100
Output: 80R 212F 373.15K
```

**Penjelasan:** Prosedur mengkonversi Celsius ke Reaumur (4/5 × C), Fahrenheit (9/5 × C + 32), dan Kelvin (C + 273.15).

---

### 3. Terurut

**Source Code:**
```go
package main

import "fmt"

func mengurutkan(a, b *int) {
	if *a > *b {
		temp := *a
		*a = *b
		*b = temp
	}
}

func main() {
	var x, y int
	fmt.Scan(&x, &y)

	for x != y {
		mengurutkan(&x, &y)
		fmt.Println(x, y)
		fmt.Scan(&x, &y)
	}
}
```

**Input & Output:**
```
Input:
5 4
2 7
19 10
11 2
6 6

Output:
4 5
2 7
10 19
2 11
```

**Penjelasan:** Prosedur menukar nilai dua bilangan jika bilangan pertama lebih besar. Loop berhenti saat kedua bilangan sama.

---

### 4. Tracing

**Source Code:**
```go
package main

import "fmt"

// a) in b,c : integer
func procB_a(b, c int) {
	b = b + c
	c = b + b + c
}

// b) in b : integer, in/out c : integer
func procB_b(b int, c *int) {
	b = b + *c
	*c = b + b + *c
}

// c) in/out b: integer, in c : integer
func procB_c(b *int, c int) {
	*b = *b + c
	c = *b + *b + c
}

// d) in/out b,c : integer
func procB_d(b, c *int) {
	*b = *b + *c
	*c = *b + *b + *c
}

func main() {
	var a int

	a = 10
	procB_a(a, a)
	fmt.Printf("a) output(a) = %d\n", a)

	a = 10
	procB_b(a, &a)
	fmt.Printf("b) output(a) = %d\n", a)

	a = 10
	procB_c(&a, a)
	fmt.Printf("c) output(a) = %d\n", a)

	a = 10
	procB_d(&a, &a)
	fmt.Printf("d) output(a) = %d\n", a)
}
```

**Output:**
```
a) output(a) = 10
b) output(a) = 40
c) output(a) = 20
d) output(a) = 50
```

**Penjelasan:** 
- a) Pass-by-value: a tidak berubah
- b) b lokal=20, *c = 10+20+10 = 40
- c) *b = 20, c lokal tidak berubah a
- d) *b = 20, *c = 20+20+10 = 50

---

### 5. Jarak Titik

**Source Code:**
```go
package main

import (
	"fmt"
	"math"
)

type titik struct {
	x, y float64
}

func jarak(P1, P2 titik) float64 {
	return math.Sqrt(math.Pow(P1.x-P2.x, 2) + math.Pow(P1.y-P2.y, 2))
}

func main() {
	var P1, P2 titik
	fmt.Scan(&P1.x, &P1.y, &P2.x, &P2.y)

	hasil := jarak(P1, P2)
	fmt.Printf("%.2f\n", hasil)
}
```

**Input & Output:**
```
Input: 0 0 3 4
Output: 5.00

Input: 1 2 4 6
Output: 5.00
```

**Penjelasan:** Fungsi menghitung jarak Euclidean antara dua titik dengan rumus √[(x1-x2)² + (y1-y2)²].

---

### 6. Persegi Panjang

**Source Code:**
```go
package main

import "fmt"

type geometry struct {
	area, perimeter int
}

type rectangle struct {
	length, width int
	color         string
	property      geometry
}

func isiData(persegi *rectangle) {
	fmt.Scan(&persegi.length, &persegi.width, &persegi.color)
}

func hitung(persegi *rectangle) {
	persegi.property.area = persegi.length * persegi.width
	persegi.property.perimeter = 2 * (persegi.length + persegi.width)
}

func main() {
	var persegi rectangle
	isiData(&persegi)
	hitung(&persegi)
	fmt.Println(persegi.property.area, persegi.property.perimeter)
}
```

**Input & Output:**
```
Input: 5 10 merah
Output: 50 30

Input: 8 6 biru
Output: 48 28
```

**Penjelasan:** Dua prosedur: isiData mengisi data, hitung menghitung luas dan keliling dengan menggunakan pointer untuk memodifikasi struct.

---

### 7. Palindrom

**Source Code:**
```go
package main

import "fmt"

const NMAX = 256

type arrInt [NMAX]int

func isiArray(T *arrInt, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i])
	}
}

func reverseArray(T *arrInt, n int) {
	for i := 0; i < n/2; i++ {
		T[i], T[n-1-i] = T[n-1-i], T[i]
	}
}

func isPalindrom(T arrInt, n int) bool {
	for i := 0; i < n/2; i++ {
		if T[i] != T[n-1-i] {
			return false
		}
	}
	return true
}

func cetakArray(T arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(T[i])
		if i < n-1 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}

func main() {
	var T arrInt
	var n int

	isiArray(&T, &n)

	fmt.Print("Array: ")
	cetakArray(T, n)

	if isPalindrom(T, n) {
		fmt.Println("Palindrom")
	} else {
		fmt.Println("Bukan palindrom")
	}

	reverseArray(&T, n)
	fmt.Print("Reversed: ")
	cetakArray(T, n)
}
```

**Input & Output:**
```
Input:
5
10 20 30 20 10

Output:
Array: 10 20 30 20 10
Palindrom
Reversed: 10 20 30 20 10
```

**Penjelasan:** Prosedur isiArray membaca data, reverseArray membalik urutan, isPalindrom mengecek simetris, cetakArray mencetak array.

---

### 8. Pertandingan Bola

**Source Code:**
```go
package main

import "fmt"

const NMAX = 100

type tabGol [NMAX]int

func inputData(t *tabGol, n *int) {
	*n = 0
	var gol int
	fmt.Scan(&gol)
	for gol >= 0 {
		t[*n] = gol
		*n++
		fmt.Scan(&gol)
	}
}

func rataan(t tabGol, n int) float64 {
	if n == 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += t[i]
	}
	return float64(total) / float64(n)
}

func main() {
	var tim1, tim2 tabGol
	var n1, n2 int

	inputData(&tim1, &n1)
	inputData(&tim2, &n2)

	fmt.Printf("Rata-rata tim 1: %.2f\n", rataan(tim1, n1))
	fmt.Printf("Rata-rata tim 2: %.2f\n", rataan(tim2, n2))
}
```

**Input & Output:**
```
Input:
3 5 2 4 -1
6 7 5 -1

Output:
Rata-rata tim 1: 3.50
Rata-rata tim 2: 6.00
```

**Penjelasan:** Prosedur inputData membaca gol hingga menemukan bilangan negatif, fungsi rataan menghitung rata-rata.

---

### 9. Nasabah Bank

**Source Code:**
```go
package main

import "fmt"

const NMAX = 2022

type nasabah struct {
	idNasabah  string
	nama       string
	namaBank   string
	noRekening string
}

type tabNasabah [NMAX]nasabah

func cetak(T tabNasabah, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].namaBank == X {
			fmt.Printf("Kode: %s , Nasabah: %s , Bank: %s , Rek: %s\n",
				T[i].idNasabah, T[i].nama, T[i].namaBank, T[i].noRekening)
		}
	}
}

func main() {
	var T tabNasabah
	var N int

	data := []nasabah{
		{"JQHK", "Elsa", "BNI", "58541"},
		{"UTBM", "Anna", "Mandiri", "46735"},
		{"VUWR", "Eunice", "Mandiri", "28997"},
		{"YRRZ", "Maul", "BJB", "104022"},
		{"HPTT", "Rayan", "BRI", "59046"},
		{"NWPY", "Bardot", "Nagari", "70739"},
		{"ECJA", "Sultan", "Mandiri", "31953"},
		{"XLYA", "James", "BCA", "581710"},
		{"OBCP", "Hansley", "BJB", "741012"},
		{"ATIS", "Cromwell", "BNI", "33795"},
	}

	for i := 0; i < 10; i++ {
		T[N] = data[i]
		N++
	}

	var bankCari string
	fmt.Scan(&bankCari)
	cetak(T, N, bankCari)
}
```

**Input & Output:**
```
Input: Mandiri

Output:
Kode: UTBM , Nasabah: Anna , Bank: Mandiri , Rek: 46735
Kode: VUWR , Nasabah: Eunice , Bank: Mandiri , Rek: 28997
Kode: ECJA , Nasabah: Sultan , Bank: Mandiri , Rek: 31953
```

**Penjelasan:** Prosedur cetak mencetak data nasabah berdasarkan nama bank yang dicari dari array of struct.

</div>
