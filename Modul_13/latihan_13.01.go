//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel number bertipe int untuk menampung bilangan bulat masukan pengguna
	var number int
	// Deklarasi variabel digit bertipe int untuk menghitung jumlah digit pada bilangan tersebut
	var digit int

	// Membaca input bilangan bulat dari pengguna
	fmt.Scan(&number)

	// Inisialisasi awal penghitung jumlah digit dengan nilai 0
	digit = 0
	// Perulangan for dengan flag boolean selesai (dimulai dari false) dan berjalan selama !selesai bernilai true
	for selesai := false; !selesai; {
		// Menambahkan 1 ke variabel digit untuk setiap digit yang berhasil dikupas
		digit++
		// Membuang satu digit paling kanan dengan pembagian bilangan bulat oleh 10
		number = number / 10
		// Memperbarui status selesai: menjadi true jika seluruh digit sudah habis (number sama dengan 0)
		selesai = number == 0
	}

	// Menampilkan total jumlah digit yang berhasil dihitung ke konsol
	fmt.Println(digit)
}