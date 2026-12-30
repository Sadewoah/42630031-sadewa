package main

import "fmt"

// celsiusKeFahrenheit mengubah suhu Celsius menjadi Fahrenheit.
func celsiusKeFahrenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

// celsiusKeKelvin mengubah suhu Celsius menjadi Kelvin.
func celsiusKeKelvin(c float64) float64 {
	return c + 273.15
}

func main() {
	var celsius float64

	fmt.Print("Masukkan suhu dalam Celsius: ")
	fmt.Scan(&celsius)

	fmt.Println("\nHasil Konversi:")
	fmt.Printf("Fahrenheit : %.2f F\n", celsiusKeFahrenheit(celsius))
	fmt.Printf("Kelvin     : %.2f K\n", celsiusKeKelvin(celsius))
}
