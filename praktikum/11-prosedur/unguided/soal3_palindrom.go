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
		fmt.Println("Array membentuk pola palindrom")
	} else {
		fmt.Println("Array tidak membentuk pola palindrom")
	}

	reverseArray(&T, n)
	fmt.Print("Array setelah reverse: ")
	cetakArray(T, n)
}
