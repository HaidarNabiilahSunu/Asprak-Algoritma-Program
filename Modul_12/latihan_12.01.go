//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel username dan password bertipe string untuk menampung kredensial masukan pengguna
	var username, password string
	// Deklarasi variabel gagal bertipe int untuk menghitung jumlah percobaan login yang salah
	var gagal int

	// Inisialisasi awal penghitung kegagalan login dengan nilai 0
	gagal = 0

	// Membaca input awal pasangan username dan password dari pengguna
	fmt.Scan(&username, &password)

	// Perulangan for yang terus berjalan selama username bukan "admin" ATAU password bukan "admin"
	for username != "admin" || password != "admin" {
		// Menambahkan 1 ke variabel gagal setiap kali percobaan login gagal
		gagal = gagal + 1
		// Membaca kembali input username dan password baru untuk dicoba pada iterasi berikutnya
		fmt.Scan(&username, &password)
	}

	// Menampilkan total jumlah percobaan login yang gagal sebelum berhasil masuk
	fmt.Println(gagal)
	// Menampilkan pesan sukses setelah perulangan berhenti (artinya kredensial sudah benar)
	fmt.Println("Login berhasil")
}