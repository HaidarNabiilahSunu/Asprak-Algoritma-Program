//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel X (angka masukan), digit1 (menyimpan digit satuan), 
	// dan digit2 (menyimpan digit di sebelah kirinya) bertipe int
	var X, digit1, digit2 int
	// Deklarasi variabel konsekutif bertipe bool untuk melacak apakah digit-digit angka saling berurutan
	var konsekutif bool

	// Membaca input nilai bilangan bulat X dari pengguna
	fmt.Scan(&X)

	// Inisialisasi awal status konsekutif dengan nilai true (mengasumsikan angka berurutan di awal)
	konsekutif = true

	// Perulangan berjalan selama X masih memiliki minimal 2 digit (X >= 10) DAN status konsekutif masih bernilai true
	for X >= 10 && konsekutif {
		// Mengambil digit paling belakang (satuan) dari X menggunakan operasi modulo 10
		digit1 = X % 10
		// Memotong digit terakhir dari X dengan pembagian integer 10
		X = X / 10
		// Mengambil digit berikutnya yang sekarang berada di posisi paling belakang
		digit2 = X % 10

		// Memeriksa apakah selisih antara digit1 dan digit2 bukan 1 (baik naik maupun turun)
		if digit1-digit2 != 1 &&
			digit2-digit1 != 1 {
			// Jika selisih bukan 1, ubah status konsekutif menjadi false dan hentikan pengecekan berikutnya
			konsekutif = false
		}
	}

	// Menampilkan hasil akhir status konsekutif (true jika seluruh digit berurutan, false jika tidak)
	fmt.Println(konsekutif)
}