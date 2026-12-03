//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel berat (untuk menampung berat masukan), total (akumulator berat keseluruhan), 
	// dan jumlah (penghitung berapa kali masukan berat dilakukan) bertipe int
	var berat, total, jumlah int

	// Perulangan for yang berjalan selama jumlah masukan masih kurang dari 3 DAN total berat masih kurang dari 50
	for jumlah < 3 && total < 50 {
		// Membaca input nilai berat baru dari pengguna pada setiap iterasi
		fmt.Scan(&berat)
		// Menambahkan nilai berat ke dalam akumulator total berat keseluruhan
		total += berat
		// Menambahkan 1 ke variabel penghitung jumlah masukan
		jumlah++
	}

	// Percabangan untuk memeriksa apakah akumulasi total berat sudah mencapai atau melebihi 50
	if total >= 50 {
		// Jika total berat sudah mencapai atau melebihi 50, tampilkan jumlah, total, dan status target tercapai
		fmt.Println(jumlah, total, "Target Tercapai")
	} else {
		// Jika perulangan berhenti karena batas percobaan (jumlah == 3) tetapi total masih di bawah 50, tampilkan status belum tercapai
		fmt.Println(jumlah, total, "Target Belum Tercapai")
	}
}