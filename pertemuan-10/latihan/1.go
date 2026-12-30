package main

import "fmt"

func main() {
	angka := make([]int, 0, 3)
	angka = append(angka, 80, 75, 90)
	angka = append(angka, 85, 92)

	angka[0] = 100

	fmt.Println(angka, len(angka), cap(angka))
}