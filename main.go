package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// nolAbsolut adalah batas suhu terendah yang mungkin (0 Kelvin) dalam Celsius.
const nolAbsolut = -273.15

// celsiusKeFahrenheit mengubah suhu Celsius menjadi Fahrenheit.
func celsiusKeFahrenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

// celsiusKeKelvin mengubah suhu Celsius menjadi Kelvin.
func celsiusKeKelvin(c float64) float64 {
	return c + nolAbsolut*-1
}

// bacaSuhu membaca input dari pengguna dan memvalidasinya.
// Input ditolak jika bukan angka atau berada di bawah nol absolut.
func bacaSuhu(reader *bufio.Reader) (float64, error) {
	teks, err := reader.ReadString('\n')
	if err != nil {
		return 0, fmt.Errorf("gagal membaca input: %w", err)
	}

	teks = strings.TrimSpace(teks)
	if teks == "" {
		return 0, fmt.Errorf("input tidak boleh kosong")
	}

	// Terima koma sebagai pemisah desimal (umum dipakai di Indonesia).
	teks = strings.Replace(teks, ",", ".", 1)

	celsius, err := strconv.ParseFloat(teks, 64)
	if err != nil {
		return 0, fmt.Errorf("%q bukan angka yang valid", teks)
	}

	if celsius < nolAbsolut {
		return 0, fmt.Errorf("suhu %.2f C mustahil, di bawah nol absolut (%.2f C)", celsius, nolAbsolut)
	}

	return celsius, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Masukkan suhu dalam Celsius: ")
	celsius, err := bacaSuhu(reader)
	if err != nil {
		fmt.Println("Input tidak valid:", err)
		os.Exit(1)
	}

	fmt.Println("\nHasil Konversi:")
	fmt.Printf("Fahrenheit : %.2f F\n", celsiusKeFahrenheit(celsius))
	fmt.Printf("Kelvin     : %.2f K\n", celsiusKeKelvin(celsius))
}
