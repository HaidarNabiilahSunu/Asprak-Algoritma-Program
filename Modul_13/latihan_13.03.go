//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel target (batas nominal donasi yang ingin dicapai), donasi (nominal sumbangan per donatur),
	// dan total (akumulator keseluruhan donasi terkumpul) bertipe int
	var target, donasi, total int
	// Deklarasi variabel jumlah bertipe int untuk menghitung banyaknya donatur atau transaksi sumbangan
	var jumlah int

	// Membaca input nilai target donasi yang harus dicapai dari pengguna
	fmt.Scan(&target)

	// Inisialisasi awal akumulator total donasi dan penghitung jumlah donatur dengan nilai 0
	total = 0
	jumlah = 0

	// Perulangan for dengan flag boolean selesai (dimulai dari false) yang berjalan selama !selesai bernilai true
	for selesai := false; !selesai; {
		// Membaca input nominal donasi baru dari donatur pada iterasi ini
		fmt.Scan(&donasi)

		// Menambahkan 1 ke variabel jumlah untuk mencatat donatur ke berapa yang sedang diproses
		jumlah++
		// Menambahkan nominal donasi saat ini ke dalam akumulator total donasi terkumpul
		total += donasi

		// Menampilkan ringkasan progres setiap donatur: nomor donatur, nominal sumbangan, dan total terkumpul sementara
		fmt.Printf("Donatur %d: Menyumbang %d. Total terkumpul: %d\n",
			jumlah, donasi, total)

		// Memperbarui status flag selesai: menjadi true jika total donasi sudah mencapai atau melebihi target
		selesai = total >= target
	}

	// Menampilkan pesan akhir setelah target tercapai beserta total donasi dan jumlah total donatur
	fmt.Printf("Target tercapai! Total donasi: %d dari %d donatur.\n",
		total, jumlah)
}