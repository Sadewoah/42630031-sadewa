package main

import (
	"fmt"
	"strconv"
	"strings"
)

// batas adalah ambang penjualan yang dianggap tinggi.
const batas = 150000

// formatRupiah mengubah angka menjadi teks berformat Rp dengan pemisah ribuan.
// Contoh: 1300000 -> "Rp1.300.000"
func formatRupiah(n int) string {
	angka := strconv.Itoa(n)

	var bagian []string
	for len(angka) > 3 {
		bagian = append([]string{angka[len(angka)-3:]}, bagian...)
		angka = angka[:len(angka)-3]
	}
	bagian = append([]string{angka}, bagian...)

	return "Rp" + strings.Join(bagian, ".")
}

func main() {
	penjualan := []int{100000, 150000, 200000, 175000, 250000, 125000, 300000}

	total := 0       // total penjualan seluruh hari
	hariTinggi := 0  // jumlah hari dengan penjualan di atas batas
	totalTinggi := 0 // total penjualan pada hari-hari tersebut

	fmt.Println("===========================================")
	fmt.Println("      LAPORAN PENJUALAN TOKO (7 HARI)      ")
	fmt.Println("===========================================")

	for i, nilai := range penjualan {
		total += nilai

		keterangan := ""
		if nilai > batas {
			hariTinggi++
			totalTinggi += nilai
			keterangan = "  <-- di atas " + formatRupiah(batas)
		}

		fmt.Printf("Hari ke-%d : %12s%s\n", i+1, formatRupiah(nilai), keterangan)
	}

	rata := float64(total) / float64(len(penjualan))

	fmt.Println("-------------------------------------------")
	fmt.Printf("Total penjualan 7 hari    : %s\n", formatRupiah(total))
	fmt.Printf("Rata-rata penjualan/hari  : %s\n", formatRupiah(int(rata)))
	fmt.Printf("Hari di atas %s    : %d hari\n", formatRupiah(batas), hariTinggi)
	fmt.Printf("Total penjualan hari tsb  : %s\n", formatRupiah(totalTinggi))
	fmt.Println("===========================================")
}
