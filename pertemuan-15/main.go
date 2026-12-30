package main

import "fmt"

// ---------------------------------------------------------------
// LATIHAN 1 - Mencetak "Halo" sebanyak n kali
// ---------------------------------------------------------------

// cetakHalo menampilkan tulisan "Halo" sebanyak n kali secara rekursif.
func cetakHalo(n int) {
	// BASE CASE: tidak ada lagi yang perlu dicetak
	if n == 0 {
		return
	}

	// RECURSIVE CASE: cetak satu kali, sisanya diserahkan ke pemanggilan berikutnya
	fmt.Println("Halo")
	cetakHalo(n - 1)
}

// ---------------------------------------------------------------
// LATIHAN 2 - Penjumlahan berurutan 1 + 2 + ... + n
// ---------------------------------------------------------------

// jumlah mengembalikan hasil penjumlahan bilangan bulat 1 sampai n.
func jumlah(n int) int {
	// BASE CASE: tidak ada angka yang dijumlahkan
	if n <= 0 {
		return 0
	}

	// RECURSIVE CASE: n ditambah hasil penjumlahan 1 sampai (n - 1)
	return n + jumlah(n-1)
}

// ---------------------------------------------------------------
// LATIHAN 3 - Menghitung banyak digit sebuah bilangan
// ---------------------------------------------------------------

// hitungDigit mengembalikan banyaknya digit dari bilangan bulat positif n.
func hitungDigit(n int) int {
	// BASE CASE: bilangan satu digit (0 sampai 9)
	if n < 10 {
		return 1
	}

	// RECURSIVE CASE: buang digit terakhir dengan n / 10, lalu hitung sisanya
	return 1 + hitungDigit(n/10)
}

func main() {
	fmt.Println("=================================================")
	fmt.Println("       LATIHAN FUNGSI REKURSIF - PERTEMUAN 15    ")
	fmt.Println("=================================================")

	// ---------- Latihan 1 ----------
	fmt.Println("\n[Latihan 1] cetakHalo(5)")
	fmt.Println("-------------------------------------------------")
	cetakHalo(5)

	// ---------- Latihan 2 ----------
	fmt.Println("\n[Latihan 2] jumlah(n) = 1 + 2 + ... + n")
	fmt.Println("-------------------------------------------------")
	for _, n := range []int{5, 10, 100} {
		fmt.Printf("jumlah(%d) = %d\n", n, jumlah(n))
	}

	// ---------- Latihan 3 ----------
	fmt.Println("\n[Latihan 3] hitungDigit(n)")
	fmt.Println("-------------------------------------------------")
	for _, n := range []int{7, 1234, 90210, 1000000} {
		fmt.Printf("hitungDigit(%d) = %d digit\n", n, hitungDigit(n))
	}

	fmt.Println("\n=================================================")
}
