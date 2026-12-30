package main

import "fmt"

// celsiusKeFahrenheit mengubah suhu dari Celsius menjadi Fahrenheit.
// Rumus: F = (C x 9/5) + 32
func celsiusKeFahrenheit(celsius float64) float64 {
	return (celsius * 9 / 5) + 32
}

// celsiusKeKelvin mengubah suhu dari Celsius menjadi Kelvin.
// Rumus: K = C + 273.15
func celsiusKeKelvin(celsius float64) float64 {
	return celsius + 273.15
}

func main() {
	var celsius float64

	fmt.Print("Masukkan suhu dalam Celsius: ")
	fmt.Scan(&celsius)

	fahrenheit := celsiusKeFahrenheit(celsius)
	kelvin := celsiusKeKelvin(celsius)

	fmt.Println()
	fmt.Printf("Suhu %.2f C jika dikonversi:\n", celsius)
	fmt.Printf("1. Fahrenheit : %.2f F\n", fahrenheit)
	fmt.Printf("2. Kelvin     : %.2f K\n", kelvin)
}
