//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel jumlahKabel (total kabel), nomorSeri (digit terakhir nomor seri), 
	// serta variabel penghitung jumlah masing-masing warna kabel (kabelMerah, kabelBiru, dll.) bertipe int
	var jumlahKabel int
	var nomorSeri int
	var kabelMerah, kabelBiru, kabelKuning, kabelPutih, kabelHitam int
	// Deklarasi variabel kabelTerakhir bertipe string untuk menyimpan warna kabel pada posisi paling akhir
	var kabelTerakhir string
	// Deklarasi variabel potong bertipe int untuk menyimpan urutan nomor kabel yang harus dipotong
	var potong int

	// Menampilkan prompt/pesan ke konsol dan membaca input jumlah kabel (rentang 3 s.d. 6)
	fmt.Print("Masukkan jumlah kabel (3-6): ")
	fmt.Scan(&jumlahKabel)

	// Menampilkan prompt dan membaca input digit terakhir dari nomor seri bom/perangkat
	fmt.Print("Masukkan digit terakhir nomor seri: ")
	fmt.Scan(&nomorSeri)

	// Validasi input: memeriksa apakah jumlah kabel berada di luar rentang yang diizinkan (kurang dari 3 atau lebih dari 6)
	if jumlahKabel < 3 || jumlahKabel > 6 {
		fmt.Println("Jumlah kabel tidak valid")
		// Menghentikan eksekusi program jika jumlah kabel tidak valid
		return
	}

	// Menampilkan instruksi untuk memasukkan kuantitas masing-masing warna kabel
	fmt.Println("Masukkan jumlah kabel berdasarkan warna:")
	fmt.Print("Merah  : ")
	fmt.Scan(&kabelMerah)
	fmt.Print("Biru   : ")
	fmt.Scan(&kabelBiru)
	fmt.Print("Kuning : ")
	fmt.Scan(&kabelKuning)
	fmt.Print("Putih  : ")
	fmt.Scan(&kabelPutih)
	fmt.Print("Hitam  : ")
	fmt.Scan(&kabelHitam)

	// Meminta input warna dari kabel terakhir (kabel di urutan paling akhir)
	fmt.Print("Masukkan warna kabel terakhir: ")
	fmt.Scan(&kabelTerakhir)

	// Percabangan utama berdasarkan jumlah total kabel (skenario permainan mirip puzzle "Keep Talking and Nobody Explodes")
	if jumlahKabel == 3 {
		// Aturan untuk 3 kabel
		if kabelMerah == 0 {
			potong = 2
		} else if kabelTerakhir == "putih" {
			potong = 3
		} else if kabelBiru > 1 {
			potong = jumlahKabel
		} else {
			potong = jumlahKabel
		}

	} else if jumlahKabel == 4 {
		// Aturan untuk 4 kabel
		if kabelMerah > 1 && nomorSeri%2 != 0 {
			potong = jumlahKabel
		} else if kabelTerakhir == "kuning" && kabelMerah == 0 {
			potong = 1
		} else if kabelBiru == 1 {
			potong = 1
		} else if kabelKuning > 1 {
			potong = jumlahKabel
		} else {
			potong = 2
		}

	} else if jumlahKabel == 5 {
		// Aturan untuk 5 kabel
		if kabelTerakhir == "hitam" && nomorSeri%2 != 0 {
			potong = 4
		} else if kabelMerah == 1 && kabelKuning > 1 {
			potong = 1
		} else if kabelHitam == 0 {
			potong = 2
		} else {
			potong = 1
		}

	} else if jumlahKabel == 6 {
		// Aturan untuk 6 kabel
		if kabelKuning == 0 && nomorSeri%2 != 0 {
			potong = 3
		} else if kabelKuning == 1 && kabelPutih > 1 {
			potong = 4
		} else if kabelMerah == 0 {
			potong = jumlahKabel
		} else {
			potong = 4
		}
	}

	// Mencetak baris baru dan menampilkan hasil akhir rekomendasi kabel yang harus dipotong ke konsol
	fmt.Println()
	fmt.Println("Jumlah kabel:", jumlahKabel)
	fmt.Println("Kabel yang harus dipotong: Kabel ke-", potong)
}