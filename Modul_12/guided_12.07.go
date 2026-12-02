//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel N (jumlah suku Fibonacci yang ingin ditampilkan), s1 (suku pertama), 
	// s2 (suku kedua), j (pencacah/counter perulangan), dan temp (variabel sementara untuk pergeseran nilai) bertipe int
	var N, s1, s2, j, temp int

	// Membaca input bilangan bulat N dari pengguna sebagai batas jumlah deret Fibonacci yang dicetak
	fmt.Scan(&N)

	// Inisialisasi nilai awal deret Fibonacci: s1 dimulai dari 0, s2 dimulai dari 1, dan pencacah j dimulai dari 0
	s1 = 0
	s2 = 1
	j = 0

	// Perulangan for yang berjalan selama nilai pencacah j masih kurang dari N (sebanyak N kali iterasi)
	for j < N {
		// Mencetak nilai suku Fibonacci saat ini (s1) diikuti dengan spasi ke konsol
		fmt.Print(s1, " ")

		// Menghitung suku Fibonacci berikutnya dengan menjumlahkan s1 dan s2, lalu menyimpannya ke variabel temp
		temp = s1 + s2
		// Menggeser nilai s2 ke s1 untuk iterasi selanjutnya
		s1 = s2
		// Menggeser nilai hasil penjumlahan sementara (temp) ke s2
		s2 = temp

		// Menambahkan 1 ke variabel pencacah j pada setiap putaran perulangan
		j = j + 1
	}
}