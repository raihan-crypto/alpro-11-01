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
