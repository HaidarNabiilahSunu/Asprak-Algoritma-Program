//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel:
	// - harga : menampung harga barang per item
	// - jumlah : menghitung total item barang yang dibeli
	// - total : akumulator jumlah harga keseluruhan sebelum diskon
	// - diskon : besar potongan harga
	// - bayar : total akhir yang harus dibayarkan setelah diskon (jika ada)
	var harga, jumlah, total, diskon, bayar int

	// Membaca input harga barang pertama dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&harga)

	// Perulangan for yang terus berjalan selama harga yang dimasukkan tidak sama dengan 0 (0 sebagai sentinel/penghenti)
	for harga != 0 {
		// Menambahkan 1 ke variabel jumlah setiap kali ada barang baru yang dimasukkan
		jumlah++
		// Menambahkan harga barang saat ini ke dalam akumulator total belanja
		total += harga
		// Membaca input harga barang berikutnya untuk diproses pada iterasi selanjutnya
		fmt.Scan(&harga)
	}

	// Menetapkan nilai awal bayar sama dengan total belanja sebelum diskon
	bayar = total

	// Percabangan untuk memeriksa apakah total belanja mencapai atau melebihi 100.000
	if total >= 100000 {
		// Menghitung besar diskon sebesar 10% dari total belanja
		diskon = total * 10 / 100
		// Menghitung nominal akhir yang harus dibayar (total dikurangi diskon)
		bayar = total - diskon
	}

	// Menampilkan hasil akhir ke konsol secara berurutan: jumlah barang, total belanja asli, dan total yang harus dibayar
	fmt.Println(jumlah, total, bayar)
}