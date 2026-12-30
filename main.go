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
	return c - nolAbsolut
}

// celsiusKeReaumur mengubah suhu Celsius menjadi Reaumur.
func celsiusKeReaumur(c float64) float64 {
	return c * 4 / 5
}

// celsiusKeRankine mengubah suhu Celsius menjadi Rankine.
func celsiusKeRankine(c float64) float64 {
	return (c - nolAbsolut) * 9 / 5
}

// wujudAir menjelaskan wujud air murni pada suhu tertentu (tekanan 1 atm).
func wujudAir(c float64) string {
	switch {
	case c <= 0:
		return "Padat (es)"
	case c >= 100:
		return "Gas (uap)"
	default:
		return "Cair"
	}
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

// tampilkanHasil mencetak seluruh hasil konversi dalam bentuk tabel.
func tampilkanHasil(celsius float64) {
	fmt.Println("\n+-------------------------------------+")
	fmt.Println("|           HASIL KONVERSI            |")
	fmt.Println("+-------------------------------------+")
	fmt.Printf("| Celsius     : %18.2f C |\n", celsius)
	fmt.Printf("| Fahrenheit  : %18.2f F |\n", celsiusKeFahrenheit(celsius))
	fmt.Printf("| Kelvin      : %18.2f K |\n", celsiusKeKelvin(celsius))
	fmt.Printf("| Reaumur     : %18.2f R |\n", celsiusKeReaumur(celsius))
	fmt.Printf("| Rankine     : %18.2f Ra|\n", celsiusKeRankine(celsius))
	fmt.Println("+-------------------------------------+")
	fmt.Printf("Wujud air pada suhu ini: %s\n", wujudAir(celsius))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=======================================")
	fmt.Println("      PROGRAM KONVERSI SUHU (Go)       ")
	fmt.Println("=======================================")

	for {
		fmt.Print("\nMasukkan suhu dalam Celsius: ")
		celsius, err := bacaSuhu(reader)
		if err != nil {
			fmt.Println("Input tidak valid:", err)
			fmt.Println("Silakan coba lagi.")
			continue
		}

		tampilkanHasil(celsius)

		fmt.Print("\nKonversi suhu lain? (y/t): ")
		jawab, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		if strings.ToLower(strings.TrimSpace(jawab)) != "y" {
			fmt.Println("\nTerima kasih telah menggunakan program ini.")
			break
		}
	}
}
