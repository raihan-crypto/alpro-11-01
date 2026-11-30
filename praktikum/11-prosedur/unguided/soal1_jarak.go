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
