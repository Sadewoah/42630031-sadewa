package main

import "fmt"

func main() {
	var nilai int
	fmt.Print("Masukkan nilai akhir: ")
	fmt.Scan(&nilai)

	if nilai < 0 || nilai > 100 {
		fmt.Println("Nilai ditolak. Harus antara 0 - 100.")
		return
	}

	var huruf, status string

	if nilai >= 85 {
		huruf, status = "A", "Lulus"
	} else if nilai >= 75 {
		huruf, status = "B", "Lulus"
	} else if nilai >= 65 {
		huruf, status = "C", "Lulus"
	} else if nilai >= 50 {
		huruf, status = "D", "Tidak Lulus"
	} else {
		huruf, status = "E", "Tidak Lulus"
	}

	fmt.Printf("\nNilai Akhir : %d\nNilai Huruf : %s\nStatus      : %s\n", nilai, huruf, status)
}