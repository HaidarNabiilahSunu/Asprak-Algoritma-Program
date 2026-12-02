//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel N (batas akhir hitungan) dan iterasi (pencacah perulangan) bertipe int
	var N, iterasi int

	// Membaca input nilai bilangan bulat N dari pengguna sebagai target batas iterasi
	fmt.Scan(&N)
	// Inisialisasi awal nilai variabel iterasi dengan angka 0
	iterasi = 0

	// Perulangan for yang akan terus berjalan selama nilai iterasi belum sama dengan N (iterasi != N)
	for iterasi != N {
		// Menambahkan 1 ke variabel iterasi pada setiap putaran perulangan
		iterasi = iterasi + 1
		// Mencetak nilai iterasi saat ini diikuti dengan spasi ke konsol
		fmt.Print(iterasi, " ")
	}
}