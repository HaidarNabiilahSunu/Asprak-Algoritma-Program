package main

import "fmt"

func main() {
	// Deklarasi variabel:
	// - jam : menampung durasi jam parkir
	// - jumlah : menghitung total transaksi atau kendaraan yang parkir
	// - total : akumulator jumlah keseluruhan biaya parkir
	// - biaya : menampung kalkulasi biaya parkir per transaksi
	var jam, jumlah, total, biaya int

	// Membaca input durasi jam parkir pertama dari pengguna sebelum masuk ke perulangan
	fmt.Scan(&jam)

	// Perulangan for yang terus berjalan selama nilai jam tidak sama dengan 0 (0 sebagai sentinel/penghenti)
	for jam != 0 {
		// Menghitung biaya dasar parkir (misal: tarif dasar 2000 per jam dikalikan durasi jam)
		biaya = jam * 2000

		// Percabangan untuk memeriksa apakah durasi parkir mencapai atau lebih dari 5 jam
		if jam >= 5 {
			// Jika parkir 5 jam atau lebih, berikan potongan/diskon biaya sebesar 2000
			biaya -= 2000
		}

		// Menambahkan biaya transaksi saat ini ke dalam akumulator total biaya keseluruhan
		total += biaya
		// Menambahkan 1 ke variabel penghitung jumlah transaksi parkir
		jumlah++

		// Membaca input durasi jam parkir berikutnya untuk dievaluasi pada iterasi selanjutnya
		fmt.Scan(&jam)
	}

	// Menampilkan hasil akhir ke konsol secara berurutan: jumlah total transaksi dan total biaya keseluruhan
	fmt.Println(jumlah, total)
}