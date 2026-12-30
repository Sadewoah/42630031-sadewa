package main

import "fmt"

func main() {
	var status string
	var jumlahHadir int

	for {
		fmt.Print("Masukkan status (Hadir/No/Stop): ")
		fmt.Scan(&status)

		if status == "Stop" {
			break
		}
		
		if status == "Hadir" {
			jumlahHadir++
		}
	}

	fmt.Println("Jumlah kehadiran:", jumlahHadir)
}