package main

import "fmt"

func main() {
	m := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	

	for i := 0; i < len(m); i++ {
		for j := 0; j < len(m[i]); j++ {
			fmt.Printf("%d ", m[i][j])
		}
		fmt.Println()
	}

	// 1. Menghitung total sesuai baris yang dipilih
	baris := 0
	totalBaris := 0

	for j := 0; j < len(m[baris]); j++ {
		totalBaris += m[baris][j]
	}

	fmt.Printf("Total baris ke-%d (indeks %d): %d\n", baris+1, baris, totalBaris)

	// 2. Menghitung total sesuai kolom yang dipilih
	kolom := 0
	totalKolom := 0

	for i := 0; i < len(m); i++ {
		if kolom < len(m[i]) {
			totalKolom += m[i][kolom]
		}
	}

	fmt.Printf("Total kolom ke-%d (indeks %d): %d\n", kolom+1, kolom, totalKolom)

	// 3. Mencari nilai tertinggi (max) dan nilai terendah (min)
	max := m[0][0]
	min := m[0][0]

	for i := 0; i < len(m); i++ {
		for j := 0; j < len(m[i]); j++ {
			if m[i][j] > max {
				max = m[i][j]
			}
			if m[i][j] < min {
				min = m[i][j]
			}
		}
	}

	fmt.Println("Nilai tertinggi:", max)
	fmt.Println("Nilai terendah:", min)

	// 4. Penjumlahan baris dan kolom antar dua matriks (m + m2)


	hasil := make([][]int, len(m))
	for i := 0; i < len(m); i++ {
		hasil[i] = make([]int, len(m[i]))
		for j := 0; j < len(m[i]); j++ {
			hasil[i][j] = m[i][j] + m2[i][j]
		}
	}

	fmt.Println("\nHasil penjumlahan matriks (m + m2):")
	for i := 0; i < len(hasil); i++ {
		for j := 0; j < len(hasil[i]); j++ {
			fmt.Printf("%d ", hasil[i][j])
		}
		fmt.Println()
	}
}