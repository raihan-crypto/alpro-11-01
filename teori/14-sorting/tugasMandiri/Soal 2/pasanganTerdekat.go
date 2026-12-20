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

func cariPasanganTerdekat(arr []int) (int, int, int) {
	titik1 := arr[0]
	titik2 := arr[1]
	jarakMin := titik2 - titik1

	for i := 1; i < len(arr)-1; i++ {
		jarak := arr[i+1] - arr[i]
		if jarak < jarakMin {
			jarakMin = jarak
			titik1 = arr[i]
			titik2 = arr[i+1]
		}
	}

	return titik1, titik2, jarakMin
}

func main() {
	var n int
	fmt.Scan(&n)

	arr := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	insertionSort(arr)
	titik1, titik2, jarak := cariPasanganTerdekat(arr)
	fmt.Printf("%d %d %d\n", titik1, titik2, jarak)
}
