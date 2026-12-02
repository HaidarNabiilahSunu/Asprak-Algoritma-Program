//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel X (angka masukan), digit (menyimpan digit satuan saat ini), 
	// dan total (akumulator penjumlahan seluruh digit) bertipe int
	var X, digit, total int

	// Membaca input nilai bilangan bulat X dari pengguna
	fmt.Scan(&X)

	// Inisialisasi awal nilai total akumulasi penjumlahan digit dengan angka 0
	total = 0

	// Perulangan for yang terus berjalan selama nilai X masih lebih besar dari 0 (mengupas digit dari belakang)
	for X > 0 {
		// Mengambil angka/digit paling belakang (satuan) dari X menggunakan operasi modulo 10
		digit = X % 10
		// Mencetak digit saat ini diikuti dengan spasi ke konsol
		fmt.Print(digit, " ")

		// Menambahkan nilai digit tersebut ke dalam variabel total
		total = total + digit
		// Memotong digit terakhir dari X dengan melakukan pembagian integer dengan angka 10
		X = X / 10
	}

	// Mencetak baris baru untuk merapikan tampilan konsol setelah perulangan selesai
	fmt.Println()
	// Menampilkan hasil akhir jumlah total penjumlahan dari seluruh digit angka X
	fmt.Println(total)
}