//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel :
	// - status : menampung string kondisi cuaca masukan
	// - durasi : menampung lama waktu (dalam menit) untuk setiap kejadian cuaca
	// - jumlahBadai : penghitung frekuensi atau total kejadian badai ("Storm")
	// - totalDurasi : akumulator jumlah keseluruhan durasi badai
	var status string
	var durasi int
	var jumlahBadai, totalDurasi int

	// Membaca input awal pasangan status cuaca dan durasi dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&status, &durasi)

	// Perulangan for yang terus berjalan selama kondisi status cuaca bernilai "Storm" (sebagai sentinel)
	for status == "Storm" {
		// Menambahkan 1 ke variabel jumlahBadai setiap kali ditemukan kejadian badai
		jumlahBadai++
		// Menambahkan durasi badai saat ini ke dalam akumulator total durasi keseluruhan
		totalDurasi += durasi

		// Membaca input status cuaca dan durasi berikutnya untuk dievaluasi pada iterasi selanjutnya
		fmt.Scan(&status, &durasi)
	}

	// Menampilkan hasil akhir jumlah total badai yang terjadi dan total akumulasi durasinya ke konsol
	fmt.Println("Total Storm =", jumlahBadai)
	fmt.Println("Total Duration =", totalDurasi, "minutes")
}