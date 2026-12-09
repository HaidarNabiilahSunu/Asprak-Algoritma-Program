//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel number bertipe int untuk menampung bilangan masukan pengguna
	var number int
	// Deklarasi variabel flag continueLoop bertipe bool untuk mengontrol apakah perulangan harus dilanjutkan
	var continueLoop bool

	// Perulangan for dengan inisialisasi continueLoop = true dan berjalan selama continueLoop bernilai true
	for continueLoop = true; continueLoop; {
		// Membaca input bilangan bulat dari pengguna pada setiap iterasi
		fmt.Scan(&number)
		// Memperbarui continueLoop: bernilai true jika number kurang dari atau sama dengan 0 (validasi input positif)
		continueLoop = number <= 0
	}

	// Menampilkan pesan bahwa bilangan yang dimasukkan sudah valid sebagai bilangan bulat positif
	fmt.Printf("%d adalah bilangan bulat positif\n", number)
}