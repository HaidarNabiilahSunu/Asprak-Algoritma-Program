//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel:
	// - target : batas akumulasi nilai yang ingin dicapai
	// - setoran : nilai setoran atau masukan pada setiap iterasi
	// - jumlah : penghitung berapa kali setoran dilakukan
	// - total : akumulator jumlah keseluruhan setoran saat ini
	var target, setoran, jumlah, total int

	// Membaca input nilai target yang harus dicapai dari pengguna
	fmt.Scan(&target)

	// Perulangan for yang terus berjalan selama akumulasi total masih kurang dari nilai target
	for total < target {
		// Membaca input nilai setoran baru pada setiap putaran perulangan
		fmt.Scan(&setoran)
		// Menambahkan nilai setoran ke dalam variabel akumulator total
		total += setoran
		// Menambahkan 1 ke variabel penghitung jumlah setoran
		jumlah++
	}

	// Menampilkan hasil akhir ke konsol: jumlah total setoran yang dilakukan dan total akumulasi akhir
	fmt.Println(jumlah, total)
}