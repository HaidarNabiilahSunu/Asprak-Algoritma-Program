# 📘 Repository Asprak-Algoritma-Program

Repositori ini berisi materi praktikum, contoh program, serta penyelesaian soal latihan untuk mata kuliah **Algoritma dan Pemrograman 1** menggunakan bahasa pemrograman **Go (Golang)** [cite: 1, 12]. Repositori ini disusun untuk mendukung kegiatan praktikum mahasiswa Program Studi S1 Informatika, Universitas Telkom [cite: 12, 13]. 
 
---

## 🏛️ Informasi Akademik & Institusi

* **Mata Kuliah** : Algoritma dan Pemrograman 1 [cite: 1, 12, 13]
* **Program Studi :** S1 Informatika [cite: 12, 13]
* **Fakultas :** Fakultas Informatika / School of Computing [cite: 12, 13]
* **Institusi :** Universitas Telkom [cite: 12, 13]
* **Penerbit Modul :** Informatics Lab, Universitas Telkom [cite: 12, 13]
* **Semester / Tahun Ajaran :** Semester Ganjil TA 2024/2025 [cite: 13]
* **Koordinator Mata Kuliah :** Prasti Eko Yunanto, S.T., M.Kom. (NIP. 19890017) [cite: 13]
* **Ketua Program Studi :** Dr. Erwin Budi Setiawan, S.Si., M.T. (NIP. 00760045) [cite: 13]

---

## 📚 Ringkasan Cakupan Modul

### 📖 Modul 2 : Input/Output (I/O), Tipe Data & Variabel
Modul 2 membahas konsep paling dasar dalam pemrograman Go, yaitu instruksi masukan (input), keluaran (output), penanganan tipe data dasar, manipulasi variabel, penggunaan operator, serta penyesuaian tipe data [cite: 1, 3, 4, 5].

#### Topik Utama :
* **📥📤 Input dan Output (I/O) :**
  * Pembacaan data dari pengguna menggunakan instruksi `fmt.Scan`, `fmt.Scanf`, dan `fmt.Scanln` [cite: 1, 7].
  * Menampilkan data ke layar monitor menggunakan `fmt.Print`, `fmt.Println`, dan `fmt.Printf` [cite: 2, 7].
* **🧠 Tipe Data & Variabel :**
  * Konsep variabel sebagai wadah penyimpanan data di lokasi memori [cite: 3].
  * Tipe data dasar Go: Integer (`int`, `int8`, `int32`, `int64`, `uint`, `uint8`, `uint32`, `uint64`), Real (`float32`, `float64`), Boolean (`bool`), Karakter (`byte`, `rune`), dan String (`string`) [cite: 3].
  * Penggunaan operator aritmatika, penggabungan string (`+`), bitwise (`&^`, `<<`, `>>`), komparasi, logika boolean (`&&`, `||`, `!`), serta operator pointer/memori (`&` dan `*`) [cite: 4].
  * Deklarasi variabel (`var a tipe` atau `a := nilai_awal`) serta pemahaman nilai bawaan (*default value*) untuk variabel yang tidak diinisialisasi [cite: 5, 6].
* **⚡ Konstanta Simbolik :**
  * Deklarasi konstanta bernilai tetap menggunakan kata kunci `const` [cite: 7].
* **🔤 Tipe Data Karakter :**
  * Penggunaan tipe data `byte` (uint8) dan `rune` (int32) berdasar acuan tabel ASCII/UTF-8 dan UTF-16 [cite: 7, 8].

#### 🎯 Contoh Soal & Pembahasan Modul 2 :
1. **Penjumlahan 5 Bilangan Bulat (`penjumlahan.go`) :** Membaca lima masukan bilangan bulat dan menampilkan hasil jumlah totalnya [cite: 8].
2. **Evaluasi Fungsi Matematika :** Menghitung nilai fungsi $f(x) = \frac{2}{x+5} + 5$ dengan tipe data riil [cite: 9].
3. **Konversi & Pergeseran ASCII (`ascii.go`) :** Membaca masukan integer untuk dicetak sebagai karakter ASCII serta melakukan pergeseran nilai karakter [cite: 9, 10].

#### 📂 Soal Latihan Modul 2 :
1. **Penelusuran Pertukaran Nilai String :** Mengamati dan menganalisis proses pertukaran nilai tiga variabel string (*swapping*) [cite: 10].
2. **Resume Biodata Mahasiswa :** Membaca nama, NIM, dan kelas mahasiswa lalu menampilkan format resume singkat [cite: 11].
3. **Perhitungan Luas Lingkaran :** Menghitung luas lingkaran berdasarkan masukan jari-jari $r$ bertipe riil [cite: 11].
4. **Konversi Suhu Fahrenheit ke Celcius :** Menghitung konversi suhu dari Fahrenheit ke Celcius dengan rumus $C = (F - 32) \times \frac{5}{9}$ [cite: 11].

---

### 📖 Modul 3 : Pendalaman I/O, Tipe Data & Variabel (Latihan 1)
Modul 3 merupakan pendalaman dari materi Modul 2 dengan fokus khusus pada *Integer Division*, operasi *Modulo*, serta teknik *Casting* atau konversi tipe data [cite: 12, 14, 15].

#### Topik Utama :
* **🔢 Integer Division (`div`) & Modulo (`mod`) :**
  * Operasi pembagian integer yang mengabaikan bagian pecahan (*floating point*) [cite: 14].
  * Operasi modulo (`%`) untuk memperoleh sisa pembagian integer [cite: 14].
  * Formula hubungan `dividend = quotient x divisor + remainder` serta penerapan pola `div` dan `mod` untuk isolasi digit bilangan [cite: 14, 15].
* **🔄 Casting & Konversi Tipe Data :**
  * Konversi eksplisit antar tipe data numerik (seperti `int(float_val)`) [cite: 15].
  * Penggunaan fungsi dari paket `strconv` (`strconv.Atoi` dan `strconv.Itoa`) untuk konversi antara `string` dan `int` [cite: 15].

#### 🎯 Contoh Soal & Pembahasan Modul  3 :
1. **Perhitungan Volume Kubus :** Menghitung volume kubus ($S^3$) berdasarkan masukan panjang sisi [cite: 16].
2. **Perhitungan Luas Segitiga :** Menghitung luas segitiga ($0.5 \times \text{alas} \times \text{tinggi}$) dari masukan alas dan tinggi [cite: 16, 17].
3. **Konversi Mata Uang (IDR ke USD) :** Menghitung konversi mata uang Rupiah ke Dolar AS dengan nilai kurs 15.000 IDR / USD [cite: 17, 18].

#### 📂 Soal Latihan Modul 3 :
1. **Pencarian Nilai $x$ dari Fungsi $f(x)$ :** Menentukan nilai $x$ apabila diketahui nilai $f(x)$ pada persamaan $f(x) = \frac{2}{x+5} + 5$ [cite: 19].
2. **Perhitungan Volume dan Luas Permukaan Bola :** Menghitung volume bola ($\frac{4}{3}\pi r^3$) dan luas kulit bola ($4\pi r^2$) dari masukan jari-jari $r$ [cite: 19].
3. **Pengecekan Tahun Kabisat :** Menentukan apakah suatu tahun merupakan tahun kabisat (habis dibagi 400 atau habis dibagi 4 tetapi tidak habis dibagi 100) dan menghasilkan nilai keluaran boolean (`true` / `false`) [cite: 19].
4. **Konversi Temperatur Celcius :** Menghitung konversi temperatur dari Celcius ke satuan Fahrenheit, Reamur, dan Kelvin [cite: 20].

---

### 📖 Modul 4 : I/O, Tipe Data & Variabel (Latihan 2)

Modul 4 merupakan kelanjutan dari modul sebelumnya dengan fokus pada pendalaman materi **I/O, tipe data, dan variabel** melalui berbagai latihan pemrograman menggunakan bahasa Go.

#### Topik Utama :

* **📥📤 Input & Output (I/O) :**
  * Menerima masukan berupa bilangan integer maupun bilangan riil menggunakan `fmt.Scan`.
  * Menampilkan hasil perhitungan menggunakan `fmt.Println` dan `fmt.Printf`.
  * Mengatur format keluaran sesuai dengan kebutuhan program.

* **🧠 Tipe Data & Variabel :**
  * Penggunaan variabel dengan tipe data `int` dan `float64`.
  * Melakukan operasi aritmatika berdasarkan data yang diberikan sebagai input.
  * Menggunakan variabel untuk menyimpan nilai sementara dan hasil perhitungan.

* **➗ Operasi Aritmatika :**
  * Penggunaan pembagian dan modulo untuk mengolah nilai input.
  * Penerapan operasi matematika dalam perhitungan seperti konversi waktu dan perhitungan BMI.

#### 🎯 Contoh Soal & Pembahasan Modul 4 :

1. **Konversi Detik ke Jam, Menit & Detik :** Mengubah masukan berupa jumlah detik menjadi satuan jam, menit, dan detik menggunakan operasi pembagian dan modulo.
2. **Pengecekan Urutan Digit Bilangan :** Menentukan apakah setiap digit pada bilangan tiga digit tersusun secara membesar dan menghasilkan keluaran boolean `true` atau `false`.
3. **Perhitungan BMI :** Menghitung nilai BMI berdasarkan berat badan dalam kilogram dan tinggi badan dalam meter dengan rumus berat badan dibagi kuadrat tinggi badan.

#### 📂 Soal Latihan Modul 4 :

1. **Perhitungan Harga Setelah Diskon :** Menghitung total belanja akhir berdasarkan total belanja awal dan persentase diskon yang diberikan.
2. **Menghitung Berat Badan dari BMI :** Menentukan berat badan seseorang berdasarkan nilai BMI dan tinggi badan dalam satuan meter.
3. **Menentukan Sisi Terpanjang Segitiga :** Menghitung panjang sisi-sisi segitiga berdasarkan koordinat tiga titik pada sistem kartesius 2 dimensi menggunakan teorema Pythagoras, kemudian menentukan sisi yang paling panjang.

---

### 📖 Modul 5 & 6 : Perulangan Berdasarkan Iterasi

Modul 5 & 6 membahas konsep *Perulangan (Looping)* dalam Algoritma dan Pemrograman 1, dengan fokus pada penggunaan *For-Loop* untuk menjalankan instruksi secara berulang berdasarkan jumlah iterasi yang telah diketahui di awal [cite: 5, 6].

#### Topik Utama :
* **🔁 Perulangan (*Looping*) :**
  * Memahami perbedaan algoritma tanpa perulangan dan dengan perulangan [cite: 3].
  * Menggunakan perulangan untuk menjalankan instruksi secara berulang hingga batas tertentu [cite: 3].
* **🔢 Perulangan Berdasarkan Iterasi (*For-Loop*) :**
  * Digunakan untuk menyelesaikan kasus dengan jumlah iterasi yang diketahui di awal [cite: 5].
  * Menggunakan variabel bertipe `integer` untuk menampung nilai iterasi, dengan variabel `init` sebagai nilai awal dan `end` sebagai nilai akhir [cite: 5].
  * Jumlah iterasi dihitung menggunakan rumus `end - init + 1`, dengan nilai iterasi bertambah satu pada setiap pengulangan [cite: 5].
* **💻 Implementasi For-Loop dalam Go :**
  * Menggunakan struktur `for` untuk melakukan perulangan dari nilai awal hingga nilai akhir [cite: 8].
  * Menggunakan `fmt.Scan` untuk menerima masukan dan `fmt.Printf` untuk menampilkan keluaran [cite: 8].
  * Menerapkan perulangan untuk mengolah data dan melakukan perhitungan secara berulang.

#### 🎯 Contoh Soal & Pembahasan Modul 5 & 6 :
1. **Cetak Barisan :** Mencetak barisan bilangan bulat dari `n` hingga `m`, dengan ketentuan `n < m` [cite: 7].
2. **Renang :** Menghitung total jarak yang ditempuh setiap perenang dalam 5 putaran berdasarkan jarak setiap putaran [cite: 9, 10].

#### 📂 Soal Latihan Modul 5 & 6 :
1. **Cetak Teks :** Mencetak sebuah string sebanyak `n` kali berdasarkan jumlah pencetakan yang dimasukkan [cite: 12].
2. **Kue :** Menghitung total berat tepung yang dibutuhkan untuk membuat 10 kue berdasarkan kebutuhan tepung setiap jenis kue [cite: 13].
3. **Perkalian :** Mengalikan setiap bilangan dalam daftar dengan indeksnya, mulai dari indeks 1 hingga `n` [cite: 14].
4. **Olahraga :** Menghitung total langkah yang diambil setiap orang selama 7 hari [cite: 15].
5. **Sandi :** Menjumlahkan digit pertama dan digit terakhir dari setiap bilangan bulat yang terdiri dari 4 digit [cite: 16].
6. **Bidang Persegi :** Menghitung luas (\(s^2\)) dan keliling (\(4s\)) persegi berdasarkan panjang sisinya [cite: 17].
7. **Koding :** Menghitung rata-rata waktu yang dihabiskan mahasiswa untuk berlatih coding setiap hari [cite: 18].
8. **Faktorial :** Menghitung nilai faktorial dari suatu bilangan bulat positif `n` [cite: 19].
9. **Faktor Bilangan :** Membuat program dalam bahasa Go untuk menentukan apakah suatu bilangan merupakan faktor dari bilangan positif `N`, dengan keluaran berupa nilai bilangan dan boolean `true` atau `false` [cite: 20].

#### 📌 Kesimpulan :
Melalui Modul 5 & 6, mahasiswa mempelajari penggunaan perulangan `for` untuk menyelesaikan berbagai permasalahan algoritma secara sistematis, mulai dari mencetak barisan bilangan hingga melakukan perhitungan matematika dan pengolahan data menggunakan bahasa pemrograman Go.

---

### 📖 Modul 7 : Latihan Soal Algoritma dan Pemrograman 1

Modul 7 merupakan latihan soal Algoritma dan Pemrograman 1 yang berfokus pada penerapan konsep dasar pemrograman untuk menyelesaikan berbagai permasalahan matematika, konversi waktu, pengolahan data, operasi Boolean, serta penggunaan perulangan dalam bahasa pemrograman Go.

#### Topik Utama :
* **📐 Perhitungan Geometri :**
  * Menghitung volume prisma segiempat berdasarkan panjang, lebar, dan tinggi.
  * Menghitung luas permukaan prisma segiempat dengan menjumlahkan luas seluruh sisinya.
* **⏱️ Konversi Waktu :**
  * Mengonversi satuan detik menjadi jam, menit, dan detik.
  * Menggunakan operasi pembagian integer (`div`) dan modulo (`mod`) untuk memperoleh hasil konversi waktu.
* **📊 Pengolahan Data Numerik :**
  * Menghitung rata-rata koordinat X, Y, dan Z dari tiga vektor tiga dimensi.
  * Menghitung rata-rata berat sejumlah bola berdasarkan data massa jenis dan volume atau berat yang diberikan.
* **🧮 Operasi Matriks :**
  * Menghitung determinan matriks berukuran \(2 \times 2\) menggunakan rumus \(D = ad - bc\).
* **🔘 Operasi Boolean :**
  * Melakukan operasi logika AND terhadap sejumlah nilai Boolean.
  * Menentukan hasil operasi berdasarkan seluruh nilai Boolean yang diberikan.
* **🔁 Perulangan dan Penjumlahan Bilangan :**
  * Menghitung jumlah seluruh bilangan ganjil di antara dua bilangan bulat positif.
  * Menerapkan perulangan tanpa menggunakan struktur percabangan `if-then`.

#### 🎯 Contoh Soal & Pembahasan Modul 7 :
1. **Prisma Segiempat :** Menghitung volume (\(V = p \times l \times t\)) dan luas permukaan prisma segiempat berdasarkan panjang, lebar, dan tinggi.
2. **Konversi Waktu :** Mengubah waktu dalam satuan detik menjadi jam, menit, dan detik menggunakan operasi `div` dan `mod`.
3. **Rata-Rata Vektor :** Menghitung nilai rata-rata masing-masing koordinat X, Y, dan Z dari tiga vektor tiga dimensi.
4. **Determinan Matriks :** Menghitung determinan matriks \(2 \times 2\) menggunakan rumus \(D = ad - bc\).
5. **Rata-Rata Berat Bola :** Menghitung rata-rata berat sejumlah bola berdasarkan data yang dimasukkan.
6. **Operasi AND :** Menghasilkan nilai Boolean dari operasi AND terhadap sejumlah nilai Boolean yang diberikan.
7. **Penjumlahan Bilangan Ganjil :** Menghitung jumlah bilangan ganjil di antara dua batas bilangan bulat positif tanpa menggunakan percabangan `if-then`.

#### 📂 Soal Latihan Modul 7 :
Modul 7 memuat tujuh soal latihan, yaitu **Prisma Segiempat, Waktu, Vektor, Determinan, Bola, AND, dan Sum Ganjil**. Setiap soal melatih penerapan konsep algoritma, operasi matematika, pengolahan input-output, serta penyusunan instruksi program untuk menghasilkan keluaran sesuai ketentuan soal.

#### 🎯 Kesimpulan :
Melalui Modul 7, mahasiswa berlatih mengimplementasikan konsep dasar Algoritma dan Pemrograman 1 dalam bahasa Go untuk menyelesaikan permasalahan geometri, konversi waktu, rata-rata data, determinan matriks, operasi Boolean, dan penjumlahan bilangan ganjil.

---

### 📖 Modul 9 : Percabangan (*If-Then*)

Modul 9 membahas konsep percabangan (*Branching*) dalam Algoritma dan Pemrograman 1, dengan fokus pada penggunaan struktur kontrol `if-then` untuk menjalankan instruksi berdasarkan kondisi atau ketentuan tertentu yang menghasilkan nilai Boolean (`true` / `false`).

#### Topik Utama :
* **🔀 Paradigma Percabangan (*Branching*) :**
  * Memahami konsep eksekusi kode program berdasarkan syarat atau ketentuan tertentu.
  * Menggunakan struktur kontrol `if-then` untuk menentukan instruksi yang akan dijalankan.
  * Memahami perbedaan eksekusi program secara sekuensial dan berdasarkan kondisi.
* **⚖️ Karakteristik If-Then :**
  * Terdiri dari dua komponen utama, yaitu kondisi (*condition*) dan aksi (*action*).
  * Kondisi harus menghasilkan nilai Boolean (`true` / `false`).
  * Aksi hanya dijalankan apabila kondisi bernilai `true`.
  * Menggunakan operator perbandingan (`<`, `>`, `<=`, `>=`, `==`, `!=`) untuk menentukan kondisi percabangan.
* **💻 Implementasi If-Then dalam Go :**
  * Menggunakan struktur `if` untuk menjalankan instruksi berdasarkan kondisi tertentu.
  * Menggunakan tanda kurung kurawal `{}` untuk membatasi bagian instruksi yang dijalankan.
  * Menerapkan percabangan untuk melakukan pemeriksaan dan pengolahan nilai.
  * Menggunakan operator aritmatika (`%`) dan logika (`&&`) dalam menentukan kondisi Boolean.

#### 🎯 Contoh Soal & Pembahasan Modul 9 :
1. **Nilai Absolut / Mutlak :** Menentukan nilai absolut dari suatu bilangan bulat. Apabila bilangan bernilai negatif, maka nilainya diubah menjadi positif menggunakan percabangan `if-then`.
2. **Bilangan Positif :** Menentukan apakah suatu bilangan bulat merupakan bilangan positif atau bukan positif, dengan menghasilkan keluaran berupa teks `"positif"` atau `"bukan positif"`.
3. **Bilangan Genap Negatif :** Menentukan apakah suatu bilangan merupakan bilangan genap negatif menggunakan operasi modulo (`%`) dan operator logika AND (`&&`), dengan keluaran Boolean (`true` / `false`).

#### 📂 Soal Latihan Modul 9 :
1. **Touring :** Menghitung jumlah motor yang diperlukan untuk mengangkut sejumlah peserta touring, dengan kapasitas setiap motor sebanyak 2 orang.
2. **Genap Negatif :** Menentukan apakah suatu bilangan merupakan bilangan genap negatif atau bukan, dengan keluaran berupa teks `"genap negatif"` atau `"bukan"`.
3. **Faktor Bilangan :** Menentukan apakah suatu bilangan merupakan faktor dari bilangan lainnya berdasarkan operasi modulo (`%`), dengan menghasilkan dua keluaran Boolean yang menyatakan apakah bilangan pertama merupakan faktor bilangan kedua dan sebaliknya.

#### 🎯 Kesimpulan :
Melalui Modul 9, mahasiswa mempelajari penggunaan struktur kontrol percabangan `if-then` untuk menjalankan instruksi berdasarkan kondisi tertentu. Materi ini diterapkan dalam berbagai permasalahan, seperti menentukan nilai absolut, memeriksa bilangan positif, mengidentifikasi bilangan genap negatif, menghitung kebutuhan kendaraan, serta menentukan faktor suatu bilangan menggunakan bahasa pemrograman Go.

---

### 📖 Modul 10 : Percabangan (*Else-If*)

Modul 10 membahas pengembangan konsep percabangan (*Branching*) dalam Algoritma dan Pemrograman 1, dengan fokus pada penggunaan struktur kontrol `else-if` untuk menentukan pilihan instruksi berdasarkan beberapa kondisi tertentu yang menghasilkan nilai Boolean (`true` / `false`). Percabangan ini memungkinkan program menjalankan aksi yang berbeda sesuai dengan kondisi yang terpenuhi.

#### Topik Utama :

- **🔀 Paradigma Percabangan (*Branching*) :**
  - Memahami konsep instruksi bersyarat untuk menentukan tindakan berdasarkan kondisi tertentu.
  - Menggunakan kondisi yang menghasilkan nilai Boolean (`true` atau `false`).
  - Memahami hubungan antara kondisi, aksi, dan aksi lain yang dijalankan berdasarkan hasil evaluasi kondisi.
- **⚖️ Karakteristik Else-If :**
  - Menjalankan aksi apabila kondisi pertama bernilai `true`.
  - Menjalankan aksi lain apabila kondisi pertama bernilai `false`.
  - Menggunakan beberapa kondisi secara berurutan untuk menentukan aksi yang sesuai.
  - Memahami bahwa hanya satu aksi yang akan dieksekusi berdasarkan kondisi yang terpenuhi.
- **🔄 Struktur Percabangan Else-If :**
  - Menggunakan bentuk `if`, `else if`, dan `else` untuk menangani beberapa kemungkinan kondisi.
  - Mengevaluasi kondisi secara berurutan hingga ditemukan kondisi yang bernilai `true`.
  - Menjalankan aksi terakhir (`else`) apabila seluruh kondisi sebelumnya bernilai `false`.
- **💻 Implementasi Else-If dalam Go :**
  - Menggunakan struktur `if`, `else if`, dan `else` dalam bahasa pemrograman Go.
  - Menggabungkan kondisi dengan operator perbandingan dan logika.
  - Mengolah masukan bertipe integer, Boolean, karakter (`rune`), dan bilangan riil (`float64`).

#### 🎯 Contoh Soal & Pembahasan Modul 10 :

1. **Pembuatan KTP :** Menentukan apakah seseorang bisa membuat KTP berdasarkan dua persyaratan, yaitu berusia minimal 17 tahun dan memiliki Kartu Keluarga (KK) menggunakan kondisi Boolean dan operator logika `&&`.
2. **Vokal atau Konsonan :** Menentukan apakah karakter yang dimasukkan merupakan huruf vokal, konsonan, atau bukan huruf menggunakan percabangan `if-else if` dan pemeriksaan karakter alfabet.
3. **Urutan Digit Bilangan :** Menentukan apakah empat digit dalam suatu bilangan terurut membesar, terurut mengecil, atau tidak terurut dengan membandingkan setiap digit menggunakan percabangan `if-else if`.

#### 📂 Soal Latihan Modul 10 :

1. **Biaya Pos :** Menghitung biaya pengiriman parsel berdasarkan berat dalam gram, dengan ketentuan biaya Rp10.000 per kilogram, biaya tambahan berdasarkan sisa berat, serta pembebasan biaya sisa berat apabila total berat melebihi 10 kg.
2. **Nilai Akhir Mata Kuliah (NAM) :** Menentukan nilai mata kuliah berdasarkan nilai akhir (NAM) dengan kategori A, AB, B, BC, C, D, dan E. Latihan ini juga membahas kesalahan penggunaan percabangan serta perbaikan alur program menggunakan `else-if`.
3. **Faktor Bilangan dan Bilangan Prima :** Menampilkan seluruh faktor dari suatu bilangan bulat, kemudian menentukan apakah bilangan tersebut termasuk bilangan prima berdasarkan jumlah faktor yang dimilikinya.

#### 🎯 Kesimpulan :

Melalui Modul 10, mahasiswa mempelajari penggunaan struktur kontrol percabangan `else-if` untuk menangani beberapa kemungkinan kondisi dalam suatu program. Materi ini diterapkan dalam berbagai permasalahan, seperti menentukan kelayakan pembuatan KTP, mengidentifikasi huruf vokal dan konsonan, memeriksa urutan digit bilangan, menghitung biaya pengiriman, menentukan nilai mata kuliah, serta mencari faktor dan bilangan prima menggunakan bahasa pemrograman Go.

---

### 📖 Modul 11 & 12 : Percabangan (*Switch-Case*)

Modul 11 membahas konsep percabangan (*Branching*) dalam Algoritma dan Pemrograman 1, dengan fokus pada penggunaan struktur kontrol `switch-case` sebagai alternatif dari `else-if` untuk menentukan pilihan instruksi berdasarkan nilai atau hasil ekspresi tertentu. Struktur ini memungkinkan program menjalankan aksi yang sesuai dengan nilai yang diperoleh tanpa harus menggunakan kondisi Boolean secara langsung.

#### Topik Utama :

- **🔀 Karakteristik Switch-Case :**
  - Memahami konsep `switch-case` sebagai alternatif penggunaan percabangan `else-if`.
  - Menggunakan ekspresi berupa operasi tipe data dasar yang menghasilkan nilai selain Boolean.
  - Memahami komponen utama `switch-case`, yaitu ekspresi, nilai (`case`), dan aksi.
  - Menggunakan `default` untuk menjalankan aksi apabila tidak terdapat nilai `case` yang sesuai.
- **⚖️ Struktur Percabangan Switch-Case :**
  - Menentukan aksi berdasarkan nilai yang dihasilkan oleh suatu ekspresi.
  - Menggunakan beberapa pilihan `case` untuk menangani berbagai kemungkinan nilai.
  - Menerapkan `switch` tanpa ekspresi untuk mengevaluasi beberapa kondisi Boolean sebagai alternatif `if-else`.
- **💻 Implementasi Switch-Case dalam Go :**
  - Menggunakan struktur `switch`, `case`, dan `default` dalam bahasa pemrograman Go.
  - Menentukan batas nilai berdasarkan indeks nilai mutu.
  - Menggabungkan kondisi dengan operator perbandingan dan logika.
  - Menerapkan `switch-case` untuk menentukan operasi aritmatika, seperti penjumlahan, pengurangan, perkalian, dan pembagian.

#### 🎯 Contoh Soal & Pembahasan Modul 11 & 12 :

1. **Konversi Waktu 24 Jam ke 12 Jam :** Mengubah format waktu dari sistem 24 jam menjadi sistem 12 jam dengan menentukan nilai jam serta keterangan `AM` atau `PM` menggunakan percabangan `switch`.
2. **Tanaman Karnivora :** Menentukan apakah suatu tanaman termasuk tanaman karnivora atau bukan, serta mengidentifikasi apakah tanaman tersebut asli Indonesia berdasarkan nama tanaman yang dimasukkan.
3. **Tarif Parkir Kendaraan :** Menghitung tarif parkir berdasarkan jenis kendaraan (motor, mobil, atau truk) dan durasi parkir, dengan biaya yang berbeda sesuai kategori kendaraan dan lama parkir.

#### 📂 Soal Latihan Modul 11 & 12 :

1. **Kelayakan Air Minum (pH) :** Menentukan apakah air layak untuk diminum berdasarkan kadar pH yang dimasukkan. Air dinyatakan layak apabila nilai pH berada pada rentang 6,5 hingga 8,6, tidak layak apabila berada di luar rentang tersebut, serta menampilkan pesan apabila nilai pH tidak valid (di luar rentang 0–14).
2. **Tarif Parkir Kendaraan :** Menghitung total biaya parkir berdasarkan jenis kendaraan dan durasi parkir. Tarif setiap jam adalah Rp2.000 untuk motor, Rp5.000 untuk mobil, dan Rp8.000 untuk truk. Durasi parkir kurang dari satu jam tetap dihitung sebagai satu jam.
3. **Kategori Bilangan dan Operasi Aritmatika :** Mengidentifikasi kategori bilangan berdasarkan karakteristiknya, kemudian melakukan operasi matematika yang sesuai, yaitu:
   - **Bilangan Ganjil :** Menghitung penjumlahan bilangan dengan bilangan berikutnya.
   - **Bilangan Genap :** Menghitung perkalian bilangan dengan bilangan berikutnya.
   - **Bilangan Kelipatan 5 :** Menghitung kuadrat dari bilangan yang dimasukkan.
   - **Bilangan Kelipatan 10 :** Membagi bilangan yang dimasukkan dengan 10.

#### 🎯 Kesimpulan :

Melalui Modul 11, mahasiswa mempelajari penggunaan struktur kontrol percabangan `switch-case` sebagai alternatif dari `else-if` untuk menentukan aksi berdasarkan nilai ekspresi atau kondisi tertentu. Materi ini diterapkan dalam berbagai permasalahan, seperti konversi waktu, identifikasi tanaman karnivora, perhitungan tarif parkir, pemeriksaan kelayakan air minum berdasarkan pH, serta pengelompokan bilangan dan penerapan operasi aritmatika menggunakan bahasa pemrograman Go.

---

### 📖 Modul 13 : Perulangan (*Repeat-Until*)

Modul 13 membahas konsep perulangan (*Looping*) dalam Algoritma dan Pemrograman 1, dengan fokus pada penggunaan struktur kontrol `repeat-until` untuk menjalankan sekumpulan instruksi secara berulang hingga kondisi berhenti terpenuhi. Materi ini juga membahas penerapan konsep `repeat-until` dalam bahasa Go yang menggunakan struktur `for` dengan kondisi berhenti dan kata kunci `break`.

#### Topik Utama :

- **🔁 Paradigma Perulangan (*Looping*) :**
  - Memahami konsep perulangan untuk menjalankan instruksi yang sama secara berulang.
  - Memahami hubungan antara perulangan `while-loop` dan `repeat-until`.
  - Membedakan kondisi perulangan dengan kondisi berhenti.
  - Memahami hubungan komplemen antara kondisi perulangan dan kondisi berhenti menggunakan operator negasi (`NOT`).
- **⚖️ Karakteristik Repeat-Until :**
  - Menjalankan sekumpulan instruksi terlebih dahulu sebelum melakukan pemeriksaan kondisi berhenti.
  - Memastikan aksi atau badan perulangan dijalankan minimal satu kali.
  - Menghentikan perulangan apabila kondisi berhenti bernilai `true`.
  - Memahami bahwa kondisi berhenti harus bernilai `false` selama perulangan masih berlangsung.
- **🔄 Struktur Perulangan Repeat-Until :**
  - Menggunakan notasi `repeat` dan `until` dalam pseudocode.
  - Memahami perbedaan struktur `repeat-until` dengan `while-loop`.
  - Menggunakan kondisi berhenti sebagai dasar untuk mengakhiri perulangan.
- **💻 Implementasi Repeat-Until dalam Go :**
  - Mengimplementasikan konsep `repeat-until` menggunakan struktur `for` dan kondisi Boolean.
  - Menggunakan operator negasi (`!`) untuk mengevaluasi kondisi berhenti.
  - Menggunakan variabel Boolean sebagai penanda berakhirnya perulangan.
  - Menerapkan perulangan untuk melakukan validasi input, mencetak deret Fibonacci, dan memproses data secara berulang.

#### 🎯 Contoh Soal & Pembahasan Modul 13 :

1. **Mencetak Kata Berulang :** Membuat program yang menerima masukan berupa sebuah kata dan jumlah pengulangan yang diinginkan pengguna. Program akan mencetak kata tersebut secara berulang hingga jumlah cetakan mencapai jumlah yang ditentukan.
2. **Validasi Bilangan Bulat Positif :** Membuat program yang terus meminta pengguna memasukkan bilangan hingga mendapatkan bilangan bulat positif. Program berhenti meminta masukan apabila nilai yang dimasukkan lebih besar dari nol.

3. **Pengecekan Kelipatan Bilangan :** Menentukan apakah bilangan X merupakan kelipatan dari bilangan Y dengan melakukan pengurangan secara berulang hingga hasil pengurangan mencapai nol atau menjadi negatif. Hasil akhirnya berupa nilai Boolean (`true` atau `false`).

#### 📂 Soal Latihan Modul 13 :

1. **Menghitung Banyak Digit Bilangan :** Menghitung jumlah digit dari suatu bilangan bulat positif dan menampilkan hasilnya sebagai bilangan bulat yang menyatakan banyaknya digit.
2. **Pembulatan ke Atas Bilangan Desimal :** Mendapatkan bilangan bulat optimal dari suatu bilangan desimal dengan melakukan penjumlahan sebesar 0,1 secara berulang hingga mencapai hasil pembulatan ke atas.
3. **Pengumpulan Donasi :** Membuat program pengumpulan donasi yang terus menerima masukan jumlah sumbangan dari setiap donatur hingga total donasi mencapai atau melebihi target. Program menampilkan jumlah donasi setiap perulangan, total donasi yang terkumpul, serta jumlah donatur.

#### 🎯 Kesimpulan :

Melalui Modul 13, mahasiswa mempelajari penggunaan struktur kontrol perulangan `repeat-until` untuk menjalankan instruksi secara berulang hingga kondisi berhenti terpenuhi. Materi ini diterapkan dalam berbagai permasalahan, seperti mencetak kata berulang, melakukan validasi input, mengecek kelipatan bilangan, menghitung jumlah digit, melakukan pembulatan ke atas, serta mengelola pengumpulan donasi menggunakan bahasa pemrograman Go.

---

## 🛠️ Cara Menjalankan Program Go

Pastikan lingkungan pemrogranan Go telah terpasang pada komputer Anda [cite: 2, 8].

1. **Menjalankan Kode Program Langsung :**
   ```bash
   go run nama_file.go
