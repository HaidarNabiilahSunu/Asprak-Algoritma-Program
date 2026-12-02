//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel n (angka masukan awal) dan j (variabel kerja/pencacah turun) bertipe int
	var n, j int

	// Membaca input bilangan bulat n dari pengguna sebagai batas awal deret
	fmt.Scan(&n)

	// Menyalin nilai n ke variabel j untuk digunakan sebagai titik awal hitung mundur (countdown)
	j = n

	// Perulangan for yang terus berjalan selama nilai j lebih besar dari 1
	for j > 1 {
		// Mencetak nilai j saat ini diikuti dengan spasi, tanda kali, dan spasi (" x ") ke konsol
		fmt.Print(j, " x ")
		// Mengurangi nilai j sebesar 1 pada setiap iterasi berikutnya (decrement)
		j = j - 1
	}

	// Mencetak angka terakhir (1) untuk menutup deret perkalian, sekaligus mengakhiri baris dengan newline
	fmt.Println(1)
}