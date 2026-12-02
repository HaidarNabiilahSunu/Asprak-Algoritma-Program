//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel N (batas akhir perulangan) dan iterasi (pencacah hitungan iterasi saat ini) bertipe int
	var N, iterasi int

	// Membaca input nilai bilangan bulat N dari pengguna sebagai batas maksimum hitungan
	fmt.Scan(&N)
	// Inisialisasi awal variabel iterasi dengan nilai 0 sebelum perulangan dimulai
	iterasi = 0

	// Perulangan tanpa henti (infinite loop menggunakan for tanpa kondisi)
	for {
		// Menambahkan 1 ke variabel iterasi pada setiap putaran perulangan
		iterasi = iterasi + 1
		// Mencetak nilai iterasi saat ini diikuti dengan spasi ke konsol
		fmt.Print(iterasi, " ")

		// Kondisi penghenti: memeriksa apakah nilai iterasi sudah mencapai batas N
		if iterasi == N {
			// Jika iterasi sama dengan N, keluar dari perulangan (loop break)
			break
		}
	}
}