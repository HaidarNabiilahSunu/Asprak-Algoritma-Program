//go:build ignore
package main

import "fmt"

func main() {
	// Deklarasi variabel x (bilangan yang akan dibagi), xi (variabel kerja untuk pengurangan berulang), 
	// y (pembagi), dan i (penghitung/quotient) bertipe int
	var x, xi, y, i int

	// Membaca dua input bilangan bulat secara berurutan: nilai x dan nilai y
	fmt.Scan(&x, &y)

	// Inisialisasi variabel penghitung hasil bagi (i) dengan 0
	i = 0
	// Menyalin nilai x ke variabel xi untuk diproses tanpa mengubah nilai asli x
	xi = x

	// Perulangan untuk melakukan simulasi operasi modulus/divisi menggunakan metode pengurangan berulang
	// Perulangan berjalan selama nilai sisa (xi) masih lebih besar atau sama dengan pembagi (y)
	for xi >= y {
		// Mengurangkan sisa nilai xi dengan pembagi y
		xi = xi - y
		// Menambahkan 1 ke variabel penghitung (i) setiap kali pengurangan berhasil dilakukan
		i = i + 1
	}

	// Menampilkan hasil akhir sisa pembagian (modulus)
	fmt.Println(x, "mod", y, "=", xi)
	// Menampilkan hasil akhir hasil bagi (div)
	fmt.Println(x, "div", y, "=", i)
}