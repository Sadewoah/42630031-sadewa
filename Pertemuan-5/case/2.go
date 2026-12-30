package main

import "fmt"

func main() {
	var totalBelanja float64
	var persenDiskon int

	fmt.Print("Masukkan total belanja: ")
	fmt.Scan(&totalBelanja)

	fmt.Print("Masukkan persentase diskon (0-100): ")
	fmt.Scan(&persenDiskon)

	nominalDiskon := totalBelanja * (float64(persenDiskon) / 100.0)
	jumlahBayar := totalBelanja - nominalDiskon

	fmt.Printf("Nominal potongan harga: %.2f\n", nominalDiskon)
	fmt.Printf("Jumlah yang harus dibayar: %.2f\n", jumlahBayar)
}