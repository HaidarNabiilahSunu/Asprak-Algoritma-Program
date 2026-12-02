//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel T (target batas nilai), V (nilai input pada setiap iterasi), 
	// total (akumulator penjumlahan nilai), dan i (variabel pencacah perulangan) bertipe int
	var T, V, total, i int

	// Membaca input bilangan bulat T dari pengguna sebagai target atau jumlah iterasi
	fmt.Scan(&T)

	// Inisialisasi awal nilai variabel total akumulasi dengan angka 0
	total = 0

	// Perulangan for yang berjalan dari i = 1 hingga i mencapai nilai T (sebanyak T kali putaran)
	for i = 1; i <= T; i++ {
		// Membaca input nilai V pada iterasi saat ini
		fmt.Scan(&V)

		// Menambahkan nilai V ke dalam variabel total untuk mengakumulasi jumlah keseluruhan
		total = total + V

		// Percabangan untuk memeriksa apakah nilai total akumulasi saat ini sudah lebih besar atau sama dengan T
		if total >= T {
			// Jika total sudah mencapai atau melebihi T, tampilkan true
			fmt.Println(true)
		} else {
			// Jika total masih kurang dari T, tampilkan false
			fmt.Println(false)
		}
	}
}