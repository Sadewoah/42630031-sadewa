package main

import (
	"fmt"
)

func main() {
	var durasi int
	var totalBiaya int

	for {
		fmt.Print("Masukkan durasi parkir (jam) atau ketik -1 untuk keluar: ")
		fmt.Scan(&durasi)

		if durasi == -1 {
			fmt.Println("Program selesai. Terima kasih!")
			break
		}

		if durasi < 0 {
			fmt.Println("Durasi tidak valid, masukkan angka positif.")
		} else if durasi == 0 {
			totalBiaya = 0
			fmt.Printf("Total biaya parkir: Rp %d\n", totalBiaya)
		} else if durasi == 1 {
			totalBiaya = 5000
			fmt.Printf("Total biaya parkir: Rp %d\n", totalBiaya)
		} else {
			totalBiaya = 5000 + ((durasi - 1) * 3000)
			fmt.Printf("Total biaya parkir: Rp %d\n", totalBiaya)
		}
		fmt.Println("-------------------------------------------------")
	}
}