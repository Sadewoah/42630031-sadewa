package main

import "fmt"

func main() {
	var angka int

	fmt.Println("=== Program Input Data Kasir ===")
	fmt.Println("Masukkan data/angka (ketik -1 untuk berhenti)")
	for {
		fmt.Print("Input angka: ")
		fmt.Scan(&angka)

		if angka == -1 {
			fmt.Println("Sistem berhenti. Terima kasih!")
			break
		}

		fmt.Printf("Angka yang dimasukkan: %d\n", angka)
	}
}