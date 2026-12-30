package main

import "fmt"

// celsiusKeFahrenheit mengubah suhu Celsius menjadi Fahrenheit.
func celsiusKeFahrenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

func main() {
	var celsius float64

	fmt.Print("Masukkan suhu dalam Celsius: ")
	fmt.Scan(&celsius)

	fmt.Printf("%.2f C = %.2f F\n", celsius, celsiusKeFahrenheit(celsius))
}
