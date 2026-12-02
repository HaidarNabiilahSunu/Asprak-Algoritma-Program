//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel string untuk warna tombol, tulisan pada tombol, dan warna strip indikator
	var warna, tulisan string
	// Deklarasi variabel integer untuk jumlah baterai, status indikator CAR dan FRK, serta angka penentu waktu lepas
	var jumlahBaterai int
	var CAR, FRK int
	var warnaStrip string
	var angka int

	// Menampilkan judul menu modul permainan puzzle bom ("The Button")
	fmt.Println("=== MODUL MENGENAI TOMBOL ===")

	// Meminta dan membaca input warna tombol dari pengguna
	fmt.Print("Masukkan warna tombol: ")
	fmt.Scan(&warna)

	// Meminta dan membaca input teks/tulisan yang tertera pada tombol
	fmt.Print("Masukkan tulisan pada tombol: ")
	fmt.Scan(&tulisan)

	// Meminta dan membaca input total jumlah baterai pada perangkat bom
	fmt.Print("Masukkan jumlah baterai: ")
	fmt.Scan(&jumlahBaterai)

	// Meminta dan membaca input status indikator CAR (1 jika menyala, 0 jika tidak)
	fmt.Print("Apakah indikator CAR menyala? (1=Ya, 0=Tidak): ")
	fmt.Scan(&CAR)

	// Meminta dan membaca input status indikator FRK (1 jika menyala, 0 jika tidak)
	fmt.Print("Apakah indikator FRK menyala? (1=Ya, 0=Tidak): ")
	fmt.Scan(&FRK)

	fmt.Println()

	// Percabangan bertingkat untuk menentukan instruksi awal interaksi tombol (tahan atau langsung lepaskan)
	if warna == "biru" && tulisan == "Abort" {
		fmt.Println("Tekan dan tahan tombol.")
		fmt.Println("Gunakan aturan Melepaskan Tombol yang Ditekan.")
		
	} else if jumlahBaterai > 1 && tulisan == "Detonate" {
		fmt.Println("Tekan dan langsung lepaskan tombol.")

	} else if warna == "putih" && CAR == 1 {
		fmt.Println("Tekan dan tahan tombol.")
		fmt.Println("Gunakan aturan Melepaskan Tombol yang Ditekan.")

	} else if jumlahBaterai > 2 && FRK == 1 {
		fmt.Println("Tekan dan langsung lepaskan tombol.")

	} else if warna == "kuning" {
		fmt.Println("Tekan dan tahan tombol.")
		fmt.Println("Gunakan aturan Melepaskan Tombol yang Ditekan.")

	} else if warna == "merah" && tulisan == "Hold" {
		fmt.Println("Tekan dan langsung lepaskan tombol.")

	} else {
		// Kondisi default jika tidak memenuhi aturan di atas, tombol harus ditahan
		fmt.Println("Tekan dan tahan tombol.")
		fmt.Println("Gunakan aturan Melepaskan Tombol yang Ditekan.")
	}

	// Blok pengecekan lanjutan: Aturan Melepaskan Tombol yang Ditekan (hanya dijalankan jika tombol harus ditahan)
	if (warna == "biru" && tulisan == "Abort") ||
		(warna == "putih" && CAR == 1) ||
		(warna == "kuning") ||
		(warna != "biru" && !(jumlahBaterai > 1 && tulisan == "Detonate") &&
			!(warna == "putih" && CAR == 1) &&
			!(jumlahBaterai > 2 && FRK == 1) &&
			!(warna == "merah" && tulisan == "Hold")) {

		fmt.Println()
		fmt.Println("=== MELEPASKAN TOMBOL ===")

		// Meminta dan membaca input warna strip lampu indikator di sebelah kanan panel
		fmt.Print("Masukkan warna strip: ")
		fmt.Scan(&warnaStrip)

		// Percabangan untuk menentukan angka spesifik pada hitung mundur saat tombol harus dilepaskan
		if warnaStrip == "biru" {
			angka = 4
		} else if warnaStrip == "putih" {
			angka = 1
		} else if warnaStrip == "kuning" {
			angka = 5
		} else {
			// Nilai default angka strip warna lain adalah 1
			angka = 1
		}

		// Menampilkan panduan angka hitung mundur terakhir untuk melepaskan tombol dengan aman
		fmt.Println("Lepaskan tombol ketika hitung mundur menunjukkan angka", angka)
	}
}