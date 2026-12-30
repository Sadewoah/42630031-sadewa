package main

import "fmt"

func main() {
	var kode int
	var menu string
	var harga int

	fmt.Println("=== KEDAI MINUMAN ===")
	fmt.Println("1. Es Teh")
	fmt.Println("2. Kopi Susu")
	fmt.Println("3. Matcha")
	fmt.Println("4. Cokelat")
	fmt.Println("=====================")
	
	fmt.Print("Masukkan kode minuman (1-4): ")
	fmt.Scan(&kode)

	switch kode {
	case 1:
		menu = "Es Teh"
		harga = 5000
	case 2:
		menu = "Kopi Susu"
		harga = 12000
	case 3:
		menu = "Matcha Latte"
		harga = 18000
	case 4:
		menu = "Jus Mangga"
		harga = 15000
	default:
		fmt.Println("\n[Error] Maaf, kode menu tidak terdaftar!")
		return

	fmt.Println("\n--- STRUK PESANAN ---")
	fmt.Printf("Kode Menu : %d\n", kode)
	fmt.Printf("Minuman   : %s\n", menu)
	fmt.Printf("Harga     : Rp %d\n", harga)
	fmt.Println("---------------------")
}