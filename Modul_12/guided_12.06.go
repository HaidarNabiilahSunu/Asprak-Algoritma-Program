//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel token bertipe string untuk menyimpan input kode token dari pengguna
	var token string

	// Membaca input token pertama dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&token)

	// Perulangan for yang terus berjalan selama token yang dimasukkan tidak sama dengan "12345abcde" (kondisi sentinel)
	for token != "12345abcde" {
		// Membaca kembali input token baru dari pengguna jika token sebelumnya salah
		fmt.Scan(&token)
	}

	// Menampilkan pesan sukses setelah perulangan berhenti (artinya token yang dimasukkan sudah benar)
	fmt.Println("Selamat Anda berhasil login")
}