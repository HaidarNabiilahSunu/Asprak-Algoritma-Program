//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel n, m (untuk persediaan/stok bahan), x, y (kebutuhan per unit), 
	// dan jumlah (penghitung total paket/siklus yang berhasil dibuat) bertipe int
	var n, m, x, y, jumlah int

	// Membaca empat input bilangan bulat secara berurutan: n, m, x, dan y dari pengguna
	fmt.Scan(&n, &m, &x, &y)

	// Inisialisasi awal nilai variabel penghitung jumlah dengan angka 0
	jumlah = 0

	// Perulangan for yang terus berjalan selama persediaan n masih mencukupi (n >= x) DAN persediaan m masih mencukupi (m >= y)
	for n >= x && m >= y {
		// Mengurangi persediaan n sebanyak x
		n = n - x
		// Mengurangi persediaan m sebanyak y
		m = m - y
		// Menambahkan 1 ke variabel jumlah setiap kali satu siklus pengurangan berhasil dilakukan
		jumlah = jumlah + 1
	}

	// Menampilkan hasil akhir total paket/siklus yang berhasil dibentuk
	fmt.Println(jumlah)
}