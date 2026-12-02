//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel xi (untuk menampung nilai input saat ini) dan total (akumulator penjumlahan) bertipe int
	var xi, total int

	// Inisialisasi awal nilai total akumulasi penjumlahan dengan angka 0
	total = 0
	// Membaca input bilangan bulat pertama dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&xi)

	// Perulangan (while-loop style dengan for di Go) yang terus berjalan selama nilai xi adalah bilangan genap (xi % 2 == 0)
	for xi%2 == 0 {
		// Menambahkan nilai xi yang genap ke dalam variabel total
		total = total + xi
		// Membaca input nilai xi berikutnya untuk dievaluasi pada iterasi selanjutnya
		fmt.Scan(&xi)
	}

	// Menampilkan hasil akhir jumlah total seluruh bilangan genap yang telah dimasukkan sebelum menemukan bilangan ganjil
	fmt.Println(total)
}