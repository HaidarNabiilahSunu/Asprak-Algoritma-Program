//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel word (kata yang akan dicetak berulang) bertipe string
	var word string
	// Deklarasi variabel repetitions (jumlah pengulangan yang diinginkan) bertipe int
	var repetitions int

	// Membaca dua input dari pengguna: kata (word) dan jumlah pengulangan (repetitions)
	fmt.Scan(&word, &repetitions)

	// Inisialisasi variabel counter bertipe int dengan nilai 0 untuk menghitung jumlah cetakan
	counter := 0
	// Perulangan for dengan klausa post/init menggunakan flag boolean `done` (dimulai dari false)
	// Loop terus berjalan selama kondisi `!done` bernilai true
	for done := false; !done; {
		// Mencetak isi variabel word ke konsol pada baris baru
		fmt.Println(word)
		// Menambahkan 1 ke variabel counter setiap kali kata berhasil dicetak
		counter++
		// Memperbarui status flag `done`: bernilai true jika counter sudah mencapai atau melebihi repetitions
		done = counter >= repetitions
	}
}