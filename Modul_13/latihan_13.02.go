//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel number bertipe float64 untuk menampung bilangan desimal masukan pengguna
	var number float64

	// Membaca input bilangan desimal dari pengguna
	fmt.Scan(&number)

	// Perulangan for dengan flag boolean selesai (dimulai dari false) dan terus berjalan selama !selesai bernilai true
	for selesai := false; !selesai; {
		// Menambahkan 0.1 ke nilai number pada setiap iterasi
		number += 0.1
		// Memeriksa apakah bagian pecahan dari number masih lebih besar dari bagian bilangan bulatnya (konversi float64(int(number)))
		if number > float64(int(number)) {
			// Mencetak nilai number dengan format 1 angka di belakang koma
			fmt.Printf("%.1f\n", number)
		}
		// Memperbarui status flag selesai: menjadi true jika number sudah mencapai atau melewati nilai bulat berikutnya,
		// dengan toleransi kecil (+ 0.0000001) untuk mengatasi ketidakpresisian representasi floating-point biner
		selesai = number >= float64(int(number+0.0000001))
	}
}