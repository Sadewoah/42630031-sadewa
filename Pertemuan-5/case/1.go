package main

import "fmt"

func main() {
	var nilai1, nilai2, nilai3 int
	fmt.Print("Masukkan nilai 1: ")
	fmt.Scan(&nilai1)
	fmt.Print("Masukkan nilai 2: ")
	fmt.Scan(&nilai2)
	fmt.Print("Masukkan nilai 3: ")
	fmt.Scan(&nilai3)

	rataRata := float64(nilai1+nilai2+nilai3) / 3.0
	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata)
}