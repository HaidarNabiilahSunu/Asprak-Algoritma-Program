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

	// Perulangan for yang terus berjalan selama username bukan "Admin" ATAU password bukan "Admin" (case-sensitive)
	for username != "Admin" || password != "Admin" {
		// Menambahkan 1 ke variabel gagal setiap kali percobaan login salah atau tidak cocok
		gagal = gagal + 1
		// Membaca kembali input username dan password baru untuk dicoba pada iterasi berikutnya
		fmt.Scan(&username, &password)
	}

	// Menampilkan total jumlah percobaan login yang gagal diikuti dengan keterangan teks
	fmt.Println(gagal, "percobaan gagal login")
}