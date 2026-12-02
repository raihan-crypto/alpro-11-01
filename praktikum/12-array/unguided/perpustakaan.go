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
