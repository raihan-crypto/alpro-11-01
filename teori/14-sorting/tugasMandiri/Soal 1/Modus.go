package main

import (
	"fmt"
)

func insertionSort(arr []int) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1

		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

func cariModus(arr []int) int {
	modus := arr[0]
	maxFrekuensi := 1
	frekuensiSekarang := 1

	for i := 1; i < len(arr); i++ {
		if arr[i] == arr[i-1] {
			frekuensiSekarang++
		} else {
			if frekuensiSekarang > maxFrekuensi {
				maxFrekuensi = frekuensiSekarang
				modus = arr[i-1]
			}
			frekuensiSekarang = 1
		}
	}

	if frekuensiSekarang > maxFrekuensi {
		modus = arr[len(arr)-1]
	}

	return modus
}

func main() {
	var n int
	fmt.Scan(&n)

	arr := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	insertionSort(arr)

	modus := cariModus(arr)
	fmt.Println(modus)
}
