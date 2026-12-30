# Program Konversi Suhu (Go)

Program konversi suhu berbasis **Command Line Interface (CLI)** yang dibuat menggunakan bahasa
pemrograman Go. Pengguna cukup memasukkan satu nilai suhu dalam derajat Celsius, lalu program
akan menampilkan hasil konversinya ke beberapa satuan suhu lain sekaligus dalam bentuk tabel.

Project ini merupakan tugas lanjutan praktikum pemrograman dengan materi pengelolaan kode
program menggunakan **Git dan GitHub**.

---

## Fitur

| No | Fitur | Keterangan |
|----|-------|------------|
| 1 | Konversi Celsius ke Fahrenheit | Rumus `(C x 9/5) + 32` |
| 2 | Konversi Celsius ke Kelvin | Rumus `C + 273.15` |
| 3 | Konversi Celsius ke Reaumur | Pengembangan tambahan, rumus `C x 4/5` |
| 4 | Konversi Celsius ke Rankine | Pengembangan tambahan, rumus `(C + 273.15) x 9/5` |
| 5 | Validasi input | Input yang bukan angka (misalnya `abc`) dan input kosong ditolak, program tidak berhenti paksa |
| 6 | Validasi batas nol absolut | Suhu di bawah `-273.15 C` ditolak karena secara fisika mustahil |
| 7 | Dukungan koma desimal | `37,5` diterima sama seperti `37.5` |
| 8 | Keterangan wujud air | Menampilkan wujud air murni pada suhu tersebut: padat, cair, atau gas |
| 9 | Konversi berulang | Program dapat dijalankan berkali-kali tanpa perlu restart |

### Pengembangan dari versi praktikum

Versi awal saat praktikum hanya melakukan konversi Celsius ke Fahrenheit dan Kelvin.
Pada versi ini ditambahkan:

1. **Validasi input** menggunakan `strconv.ParseFloat` sehingga karakter non-angka tidak
   membuat program menghasilkan nilai `0` secara diam-diam.
2. **Validasi nol absolut**, menolak suhu yang lebih rendah dari `-273.15 C`.
3. **Dua satuan konversi tambahan**, yaitu Reaumur dan Rankine.
4. **Keterangan wujud air** dan **perulangan konversi** agar program lebih interaktif.

---

## Teknologi yang Digunakan

- **Bahasa pemrograman:** Go (Golang) 1.27
- **Package standar:** `fmt`, `bufio`, `os`, `strconv`, `strings`
- **Version control:** Git
- **Repository hosting:** GitHub
- **Editor:** Visual Studio Code
- **Sistem operasi pengembangan:** Windows 11

Program ini tidak menggunakan dependency eksternal sama sekali, sehingga tidak perlu
menjalankan `go mod tidy` atau mengunduh package tambahan.

---

## Cara Menjalankan Program

### 1. Clone repository

```bash
git clone https://github.com/Sadewoah/42630031-sadewa.git
cd 42630031-sadewa
```

### 2. Pastikan Go sudah terpasang

```bash
go version
```

### 3. Jalankan program

```bash
go run ./pertemuan-9
```

Atau dengan menyebut file-nya langsung:

```bash
go run pertemuan-9/main.go
```

### 4. (Opsional) Build menjadi file executable

```bash
go build -o konversi-suhu.exe ./pertemuan-9
./konversi-suhu.exe
```

> Catatan: file `.exe` hasil build sengaja tidak diunggah ke repository karena sudah
> diabaikan melalui `.gitignore`.

---

## Contoh Output

```
=======================================
      PROGRAM KONVERSI SUHU (Go)
=======================================

Masukkan suhu dalam Celsius: 37.5

+-------------------------------------+
|           HASIL KONVERSI            |
+-------------------------------------+
| Celsius    :               37.50 C  |
| Fahrenheit :               99.50 F  |
| Kelvin     :              310.65 K  |
| Reaumur    :               30.00 R  |
| Rankine    :              559.17 Ra |
+-------------------------------------+
Wujud air pada suhu ini: Cair

Konversi suhu lain? (y/t): y

Masukkan suhu dalam Celsius: abc
Input tidak valid: "abc" bukan angka yang valid
Silakan coba lagi.

Masukkan suhu dalam Celsius: -500
Input tidak valid: suhu -500.00 C mustahil, di bawah nol absolut (-273.15 C)
Silakan coba lagi.

Masukkan suhu dalam Celsius: 100

+-------------------------------------+
|           HASIL KONVERSI            |
+-------------------------------------+
| Celsius    :              100.00 C  |
| Fahrenheit :              212.00 F  |
| Kelvin     :              373.15 K  |
| Reaumur    :               80.00 R  |
| Rankine    :              671.67 Ra |
+-------------------------------------+
Wujud air pada suhu ini: Gas (uap)

Konversi suhu lain? (y/t): t

Terima kasih telah menggunakan program ini.
```

---

## Struktur Project

```
s-golang/
├── go.mod                 # Definisi module Go
├── .gitignore             # Daftar file yang diabaikan Git
├── README.md              # Dokumentasi project
├── pertemuan-9/
│   └── main.go            # Program utama konversi suhu (tugas pertemuan 9)
├── Pertemuan-5/           # Latihan praktikum pertemuan 5
├── pertemuan-7/           # Latihan praktikum pertemuan 7
├── pertemuan-10/          # Latihan praktikum pertemuan 10
└── pertemuan-12/          # Latihan praktikum pertemuan 12
```

---

## Identitas Mahasiswa

| | |
|---|---|
| **Nama** | Sadewa Bharaka Mahaputra |
| **NIM** | 42630031 |
| **Mata Kuliah** | Praktikum Algoritma dan Pemrograman |
| **Tugas** | Pengelolaan Project Go dengan Git dan GitHub |
