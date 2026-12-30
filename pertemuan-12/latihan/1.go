package main

import "fmt"

func main() {
	mahasiswa := []string{"A", "B", "C"}
	matkul := []string{"Algoritma", "Basis Data", "Matematika"}

	// Baris = mahasiswa (A, B, C)
	// Kolom = mata kuliah (Algoritma, Basis Data, Matematika)
	nilai := [][]float64{
		{80, 85, 90},
		{75, 88, 82},
		{90, 92, 85},
	}

	// 1. Tampilkan tabel nilai mahasiswa
	fmt.Println("=== Daftar Nilai Mahasiswa ===")
	fmt.Printf("%-12s", "Mahasiswa")
	for j := 0; j < len(matkul); j++ {
		fmt.Printf("%-14s", matkul[j])
	}
	fmt.Println()

	for i := 0; i < len(nilai); i++ {
		fmt.Printf("%-12s", mahasiswa[i])
		for j := 0; j < len(nilai[i]); j++ {
			fmt.Printf("%-14.0f", nilai[i][j])
		}
		fmt.Println()
	}

	// 2. Total nilai dan rata-rata nilai per mahasiswa (per baris)
	fmt.Println("\n=== Total & Rata-rata Nilai per Mahasiswa ===")
	rataMhs := make([]float64, len(nilai))

	for i := 0; i < len(nilai); i++ {
		var totalBaris float64
		for j := 0; j < len(nilai[i]); j++ {
			totalBaris += nilai[i][j]
		}
		rataMhs[i] = totalBaris / float64(len(nilai[i]))
		fmt.Printf("Mahasiswa %s -> Total: %.0f | Rata-rata: %.2f\n", mahasiswa[i], totalBaris, rataMhs[i])
	}

	// 3. Total nilai dan rata-rata nilai per mata kuliah (per kolom)
	fmt.Println("\n=== Total & Rata-rata Nilai per Mata Kuliah ===")
	var totalRataMatkul float64

	for j := 0; j < len(matkul); j++ {
		var totalKolom float64
		for i := 0; i < len(nilai); i++ {
			totalKolom += nilai[i][j]
		}
		rataMk := totalKolom / float64(len(nilai))
		totalRataMatkul += rataMk
		fmt.Printf("%-12s -> Total: %.0f | Rata-rata: %.2f\n", matkul[j], totalKolom, rataMk)
	}
	fmt.Printf("Total rata-rata seluruh mata kuliah: %.2f\n", totalRataMatkul)

	// 4. Tentukan nilai maksimum (maks) dan minimum (min)
	maksVal := nilai[0][0]
	minVal := nilai[0][0]
	barisMaks, kolomMaks := 0, 0
	barisMin, kolomMin := 0, 0

	for i := 0; i < len(nilai); i++ {
		for j := 0; j < len(nilai[i]); j++ {
			if nilai[i][j] > maksVal {
				maksVal = nilai[i][j]
				barisMaks, kolomMaks = i, j
			}
			if nilai[i][j] < minVal {
				minVal = nilai[i][j]
				barisMin, kolomMin = i, j
			}
		}
	}

	fmt.Println("\n=== Nilai Maksimum & Minimum ===")
	fmt.Printf("Nilai maksimum: %.0f (Mahasiswa %s - %s)\n", maksVal, mahasiswa[barisMaks], matkul[kolomMaks])
	fmt.Printf("Nilai minimum : %.0f (Mahasiswa %s - %s)\n", minVal, mahasiswa[barisMin], matkul[kolomMin])
}