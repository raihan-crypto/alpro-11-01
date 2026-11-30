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
