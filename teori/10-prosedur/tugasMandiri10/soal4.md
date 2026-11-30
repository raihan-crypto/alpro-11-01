# Laporan Penelusuran (Tracing) Soal 4

## Potongan Program
```pascal
 1 procedure procX(...)
 2 algoritma
 3    p <- p * 2
 4    q <- p + q
 5 endprogram
 6 
 7 program tracing3
 8 kamus
 9    m : integer
10 algoritma
11    m <- 5
12    procX(m, m)
13    output(m)
14 endprogram
```

---

## Analisis Penelusuran (Tracing) untuk Setiap Pilihan Parameter

### Pilihan a) `in p, q : integer`
- **Mekanisme**: Parameter `p` dan `q` keduanya adalah parameter masukan (*pass-by-value*).
- **Langkah Penelusuran**:
  1. Pada baris 11, `m <- 5`.
  2. Pada baris 12, `procX(m, m)` dipanggil. Parameter formal `p` disalin dengan nilai `m` (5), dan `q` disalin dengan nilai `m` (5).
  3. Baris 3: `p <- p * 2` $\rightarrow p = 5 \times 2 = 10$.
  4. Baris 4: `q <- p + q` $\rightarrow q = 10 + 5 = 15$.
  5. Prosedur berakhir. Karena `p` dan `q` bersifat *pass-by-value* (variabel lokal dalam prosedur), modifikasi terhadap keduanya tidak berdampak pada variabel `m` di program utama.
- **Nilai yang ditampilkan pada baris ke-13**: **`5`**

---

### Pilihan b) `in p : integer, in/out q : integer`
- **Mekanisme**: Parameter `p` adalah parameter masukan (*pass-by-value*), sedangkan `q` adalah parameter masukan/keluaran (*pass-by-reference* yang merujuk langsung ke variabel aktual `m`).
- **Langkah Penelusuran**:
  1. Pada baris 11, `m <- 5`.
  2. Pada baris 12, `procX(m, m)` dipanggil. `p` menerima salinan nilai `5`, sedangkan `q` mengacu ke alamat variabel `m`.
  3. Baris 3: `p <- p * 2` $\rightarrow p = 5 \times 2 = 10$. Variabel `m` belum berubah karena `p` adalah *pass-by-value*.
  4. Baris 4: `q <- p + q` $\rightarrow q = 10 + 5 = 15$. Karena `q` adalah *pass-by-reference*, perubahan nilai `q` langsung mengubah variabel `m` menjadi `15`.
  5. Prosedur berakhir.
- **Nilai yang ditampilkan pada baris ke-13**: **`15`**

---

### Pilihan c) `in/out p : integer, in q : integer`
- **Mekanisme**: Parameter `p` adalah parameter masukan/keluaran (*pass-by-reference* yang merujuk langsung ke variabel `m`), sedangkan `q` adalah parameter masukan (*pass-by-value*).
- **Langkah Penelusuran**:
  1. Pada baris 11, `m <- 5`.
  2. Pada baris 12, `procX(m, m)` dipanggil. `p` mengacu ke variabel `m`, sedangkan `q` menerima salinan nilai awal `m` yaitu `5`.
  3. Baris 3: `p <- p * 2` $\rightarrow p = 5 \times 2 = 10$. Karena `p` mengacu ke `m`, maka nilai variabel `m` langsung berubah menjadi `10`.
  4. Baris 4: `q <- p + q` $\rightarrow q = 10 + 5 = 15$. Karena `q` adalah *pass-by-value*, perubahan pada `q` tidak berpengaruh ke `m`.
  5. Prosedur berakhir. Nilai terakhir `m` tetap `10` (dari hasil baris 3).
- **Nilai yang ditampilkan pada baris ke-13**: **`10`**

---

### Pilihan d) `in/out p, q : integer`
- **Mekanisme**: Kedua parameter `p` dan `q` adalah parameter masukan/keluaran (*pass-by-reference*). Karena pemanggilan dilakukan dengan argumen yang sama `procX(m, m)`, maka `p` dan `q` mengalami *aliasing* (merujuk ke alamat memori variabel `m` yang sama).
- **Langkah Penelusuran**:
  1. Pada baris 11, `m <- 5`.
  2. Pada baris 12, `procX(m, m)` dipanggil. Keduanya (`p` dan `q`) merujuk ke variabel `m`.
  3. Baris 3: `p <- p * 2` $\rightarrow p = 5 \times 2 = 10$. Karena `p` merujuk ke `m`, maka `m` bernilai `10`. Karena `q` juga merujuk ke `m`, maka nilai `q` saat ini juga bernilai `10`.
  4. Baris 4: `q <- p + q` $\rightarrow q = 10 + 10 = 20$. Nilai `m` di memori diperbarui menjadi `20`.
  5. Prosedur berakhir.
- **Nilai yang ditampilkan pada baris ke-13**: **`20`**
  *(Catatan: Pada model implementasi copy-in/copy-out, jika `q` disalin balik terakhir ke `m`, hasilnya 15; jika `p` disalin terakhir, hasilnya 10. Namun pada konsep pointer/reference sejati seperti pada bahasa C/C++/Go, hasilnya adalah 20).*

---

## Ringkasan Jawaban Baris ke-13

| Pilihan Parameter Formal | Nilai `output(m)` di Baris 13 |
|---|---|
| **a) in p, q : integer** | **`5`** |
| **b) in p : integer, in/out q : integer** | **`15`** |
| **c) in/out p : integer, in q : integer** | **`10`** |
| **d) in/out p, q : integer** | **`20`** |
