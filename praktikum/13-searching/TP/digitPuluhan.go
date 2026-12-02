package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	// Cari digit puluhan
	digit := (n / 10) % 10

	fmt.Printf("Digit puluhan dari %d adalah %d\n", n, digit)
}
