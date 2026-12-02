//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel uang (untuk menampung nominal setiap transaksi masuk) dan saldo (akumulator total uang) bertipe int
	var uang, saldo int

	// Inisialisasi awal nilai saldo dengan angka 0
	saldo = 0

	// Membaca input nilai transaksi pertama dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&uang)

	// Perulangan for yang terus berjalan selama nilai input uang tidak sama dengan 0 (0 bertindak sebagai kondisi penghenti/sentinel)
	for uang != 0 {
		// Menambahkan nilai nominal uang yang dimasukkan ke dalam akumulator saldo
		saldo = saldo + uang
		// Membaca input nilai uang berikutnya untuk dievaluasi pada iterasi selanjutnya
		fmt.Scan(&uang)
	}

	// Menampilkan hasil akhir jumlah total seluruh akumulasi saldo setelah perulangan berhenti
	fmt.Println(saldo)
}