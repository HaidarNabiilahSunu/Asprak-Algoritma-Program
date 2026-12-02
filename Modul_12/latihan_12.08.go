//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel bilangan (untuk menampung angka masukan) dan digit (untuk menyimpan setiap angka satuan yang dikupas) bertipe int
	var bilangan, digit int

	// Membaca input bilangan bulat dari pengguna
	fmt.Scan(&bilangan)

	// Perulangan for yang terus berjalan selama nilai bilangan masih lebih besar dari 0
	for bilangan > 0 {
		// Mengambil angka/digit paling belakang (satuan) dari bilangan menggunakan operasi modulo 10
		digit = bilangan % 10
		// Mencetak nilai digit tersebut ke konsol pada baris baru
		fmt.Println(digit)
		// Memotong digit terakhir dari bilangan dengan melakukan pembagian integer dengan angka 10
		bilangan = bilangan / 10
	}
}