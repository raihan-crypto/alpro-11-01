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
