Implementasi **Lexical Analyzer (Tokenizer)** menggunakan bahasa pemrograman Go (Golang). Program ini membaca file kode sumber C++ sederhana (operasi aritmatika dan assignment) melalui CLI (command-line interface), memecahnya menjadi potongan lexeme, lalu memvalidasi setiap potongan menggunakan 5 modul Deterministic Finite Automaton (DFA) berdasarkan urutan prioritas.

## Anggota Kelompok

| Nama Lengkap             | NIM          |
| :----------------------- | :----------- |
| Dimas Ramadhan Syahputra | 108072500034 |
| Arsya Agatha Y.R.        | 108072500027 |
| Nathanza Khiardjuda Feba | 108072500092 |

## Struktur Folder

```text
.
├── docs/                      # File PDF untuk Tugas
│   └── hasil-running.pdf      # Hasil Run Program
│   └── modulDFA.pdf           # Rancangan manual State Transition Diagram DFA
├── test/
│   ├── accept.cpp             # Contoh input valid
│   └── reject.cpp             # Contoh input tidak valid
├── go.mod                     # Inisialisasi modul Go
├── main.go                    # Entry point program, pembacaan file .cpp, dan pencetakan output
├── splitter.go                # Tahap 1: Pemecahan string source code menjadi slice lexeme
├── dfa.go                     # Tahap 2: Implementasi 5 modul DFA eksplisit dan koordinator token
└── README.md                  # Dokumentasi proyek dan panduan penggunaan
```

# Panduan Instalasi & Running

## 1. Prasyarat Sistem

- **Go (Golang)** versi `1.20` atau lebih baru sudah terpasang di perangkat
  ```bash
  go version
  ```
- _Git_: (opsional, untuk melakukan _clone_ repository).

---

## 2. Langkah Instalasi & Persiapan

1. _Clone_ repository ini ke direktori lokal, lalu masuk ke folder proyek:
   ```bash
   git clone https://github.com/dimaskuy/go-cpp-validator
   cd go-cpp-validator
   ```
2. Jika belum ada `go.mod` di folder, jalankan inisialisasi modul sekali:
   ```bash
   go mod init lexical-analyzer
   ```

---

## 3. Cara Menjalankan Program (CLI)

Jalankan program melalui terminal dengan menyertakan argumen berupa _path_ menuju berkas `.cpp` yang ingin diuji:

```bash
go run . <test/accept.cpp> (atau <test/accept.cpp>)
```

---

## Contoh Input & Output Pengujian

### 1. Pengujian Input Valid (`test/accept.cpp`)

**Isi file c++:**

```cpp
total = ((harga + 500) * jumlah);
```

**Perintah:**

```bash
go run . test/accept.cpp
```

**Output di Terminal:**

```text
[VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI]
```

### 2. Pengujian Input Tidak Valid (`test/reject.cpp`)

**Isi berkas:**

```cpp
2total = 10 + 3.14;
```

**Perintah:**

```bash
go run . test/reject.cpp
```

**Output di Terminal:**

```text
Syntax Error
```

### 3. Pengujian Saat File Tidak Ditemukan

Jika program dijalankan tanpa argumen _path_ atau _path_ berkas tidak valid:

**Perintah:**

```bash
go run .
```

**Output di Terminal:**

```text
Syntax Error
```
