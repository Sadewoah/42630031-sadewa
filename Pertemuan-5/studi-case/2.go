package main

import "fmt"

func main() {
	var ipk float64
	var sks int
	var terimaBeasiswaLain bool
	var penghasilanOrtu int
	
	fmt.Print("Masukkan IPK: ")
	fmt.Scan(&ipk)

	fmt.Print("Masukkan total SKS: ")
	fmt.Scan(&sks)

	fmt.Print("Menerima beasiswa lain? (true/false): ")
	fmt.Scan(&terimaBeasiswaLain)

	fmt.Print("Masukkan penghasilan ortu (tanpa titik): ")
	fmt.Scan(&penghasilanOrtu)

	fmt.Println("\n--- HASIL SELEKSI ---")

	if ipk >= 3.50 && sks >= 60 && terimaBeasiswaLain == false && penghasilanOrtu <= 5000000 {
		fmt.Println("Status: SELAMAT! Anda memenuhi semua syarat untuk mengikuti program.")
	} else {
		fmt.Println("Status: MAAF. Anda TIDAK LAYAK mengikuti program karena:")

		if ipk < 3.50 {
			fmt.Printf("- IPK Anda (%.2f) kurang dari (<= 3.50)\n", ipk)
		}
		if sks < 60 {
			fmt.Printf("- SKS Anda (%d) belum mencapai batas minimal (60 SKS)\n", sks)
		}
		if terimaBeasiswaLain == true {
			fmt.Println("- Anda sedang menerima beasiswa dari tempat lain")
		}
		if penghasilanOrtu > 5000000 {
			fmt.Printf("- Penghasilan orang tua (Rp %d) melebihi batas maksimal (Rp 5.000.000)\n", penghasilanOrtu)
		}
	}
}