//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel x (bilangan yang akan dibagi), y (pembagi), 
	// dan hasil (penghitung hasil bagi atau quotient) bertipe int
	var x, y, hasil int

	// Membaca dua input bilangan bulat secara berurutan: nilai x dan nilai y dari pengguna
	fmt.Scan(&x, &y)

	// Inisialisasi awal variabel penghitung hasil bagi dengan nilai 0
	hasil = 0

	// Perulangan for untuk mensimulasikan operasi pembagian menggunakan metode pengurangan berulang
	// Perulangan akan terus berjalan selama nilai x masih lebih besar atau sama dengan y (x >= y)
	for x >= y {
		// Mengurangkan nilai x dengan pembagi y pada setiap putaran
		x = x - y
		// Menambahkan 1 ke variabel hasil setiap kali proses pengurangan berhasil dilakukan
		hasil = hasil + 1
	}

	// Menampilkan hasil akhir dari operasi pembagian (quotient) ke konsol
	fmt.Println(hasil)
}