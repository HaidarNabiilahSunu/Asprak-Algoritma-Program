//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel x (nilai awal yang dikurangi secara berulang) dan y (nilai pengurang tiap langkah) bertipe int
	var x, y int
	// Deklarasi variabel flag selesai bertipe bool untuk menandai kapan proses pengurangan harus berhenti
	var selesai bool

	// Membaca dua input bilangan bulat secara berurutan: nilai x dan nilai y dari pengguna
	fmt.Scan(&x, &y)

	// Perulangan for dengan inisialisasi flag selesai = false dan berjalan selama kondisi !selesai bernilai true
	for selesai = false; !selesai; {
		// Mengurangkan nilai x dengan y pada setiap iterasi
		x = x - y
		// Mencetak nilai x terbaru setelah dikurangi ke konsol
		fmt.Println(x)
		// Memperbarui status selesai: menjadi true jika x sudah kurang dari atau sama dengan 0 (sesuai protokol, ditulis dengan kata)
		selesai = x <= 0
	}

	// Mencetak hasil ekspresi boolean (true jika nilai akhir x tepat sama dengan 0, false jika negatif)
	fmt.Println(x == 0)
}