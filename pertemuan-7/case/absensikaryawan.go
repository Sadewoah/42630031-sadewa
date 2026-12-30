package main

import (
	"fmt"
)

func main() {
	var hadir int
	var tidakHadir int
	var status int

	for hari := 1; hari <= 7; hari++ {
		if hari == 7 {
			fmt.Println("Hari ke-7: Hari Minggu Libur - Absensi Dilewati")
			continue
		}

		// Tambahkan info opsi -1 untuk berhenti
		fmt.Printf("Hari ke-%d - Masukkan status kehadiran (1 = Hadir, 0 = Tidak Hadir, -1 = Keluar): ", hari)
		fmt.Scan(&status)

		// Cek apakah user ingin berhenti (pakai break)
		if status == -1 {
			fmt.Println("Proses input absensi dihentikan lebih awal.")
			break
		} else if status == 1 {
			hadir++
		} else if status == 0 {
			tidakHadir++
		} else {
			fmt.Println("Input tidak dikenali, dianggap Tidak Hadir.")
			tidakHadir++
		}
	}

	fmt.Println("\n--- Rekap Absensi ---")
	fmt.Printf("Jumlah hari hadir       : %d hari\n", hadir)
	fmt.Printf("Jumlah hari tidak hadir : %d hari\n", tidakHadir)
}