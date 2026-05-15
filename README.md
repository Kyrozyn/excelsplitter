# ✂️ Excel Splitter

Aplikasi ini dibuat untuk memecah file Excel besar menjadi beberapa file kecil. (Dipecah per row, misalnya 1 file jadi berapa row gitu)

## 🛠️ Teknologi yang Digunakan

- **Bahasa Pemrograman**: [Go (Golang)](https://go.dev/)
- **GUI Framework**: [Fyne v2](https://fyne.io/)
- **Excel Library**: [Excelize v2](https://github.com/xuri/excelize)

## 🚀 Cara Memulai

### Prasyarat
Pastikan Anda telah menginstal [Go](https://go.dev/doc/install) (versi 1.16 atau lebih baru disarankan). Karena menggunakan Fyne, Anda mungkin memerlukan kompiler C/C++ untuk kompilasi (seperti GCC di Windows melalui MinGW-w64 atau TDM-GCC).

### 1. Clone atau Unduh Repositori
Unduh seluruh file proyek ini ke komputer Anda.

### 2. Instal Dependensi
Buka terminal / Command Prompt di direktori proyek, lalu jalankan:
```bash
go mod tidy
```

### 3. Menjalankan Aplikasi
Untuk menjalankan aplikasi langsung tanpa mengompilasi:
```bash
go run main.go
```

### 4. Membangun File Executable
Untuk membuat file `.exe` (Windows) tanpa menampilkan jendela console di latar belakang:
```bash
go build -ldflags "-H=windowsgui" -o ExcelSplitter.exe main.go
```

## 📖 Cara Penggunaan

1. Jalankan aplikasi **Excel Splitter**.
2. Klik tombol **📂 Pilih File Excel** dan pilih file `.xlsx` yang ingin Anda pecah.
3. Di bagian **⚙️ Pengaturan**:
   - Masukkan **Jumlah baris per file** (contoh default: `100000`).
   - Centang **Sertakan header (baris pertama) di setiap file output** jika ingin baris pertama file asal selalu ada di setiap file baru.
4. Klik tombol **✂️ SPLIT FILE**.
5. Tunggu hingga proses selesai. Progres dan log log akan diperbarui secara berkala.
6. File hasil split akan otomatis disimpan di folder yang sama dengan file sumber asli dengan akhiran nama `_part1.xlsx`, `_part2.xlsx`, dst.