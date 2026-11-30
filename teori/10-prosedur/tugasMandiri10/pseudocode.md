# Tugas Individu: Procedure (Pekan 10)
**Mata Kuliah**: Algoritma Pemrograman (CDK1GAB4)

---

## #1. Soal Paket Donat

### Deskripsi Masalah
Program digunakan untuk mengemas donat ke dalam paket-paket tertentu. Mengimplementasikan sebuah prosedur untuk menghitung banyak paket isi 12, paket isi 6, dan satuan (isi 1).

### Pseudocode
```pascal
program PaketDonat
kamus
    total : integer
    p12, p6, p1 : integer

procedure kemasDonat(in total : integer, in/out p12, p6, p1 : integer)
{ I.S. terdefinisi bilangan bulat yang menyatakan total donat
  F.S. variabel p12, p6 dan p1 berisi banyak paket isi 12, 6 dan 1 dari total donat }
kamus
    sisa : integer
algoritma
    p12 <- total div 12
    sisa <- total mod 12
    p6 <- sisa div 6
    p1 <- sisa mod 6
endprocedure

algoritma
    input(total)
    kemasDonat(total, p12, p6, p1)
    output(p12, " paket isi 12")
    output(p6, " paket isi 6")
    output(p1, " satuan")
endprogram
```

---

## #2. Soal Konversi Berat

### Deskripsi Masalah
Program mengonversi berat dalam satuan kilogram (kg) ke dalam satuan gram (g), ons, dan pon menggunakan sebuah prosedur.
- Perhitungan: $\text{gram} = \text{kg} \times 1000$, $\text{ons} = \text{gram} / 100$, $\text{pon} = \text{gram} / 500$.

### Pseudocode
```pascal
program KonversiBerat
kamus
    kg, gram, ons, pon : real

procedure konversiBerat(in kg : real, in/out gram, ons, pon : real)
{ I.S. terdefinisi bilangan riil yang menyatakan berat dalam satuan kilogram (kg)
  F.S. variabel gram, ons, dan pon berisi hasil konversi kilogram dalam satuan gram, ons, dan pon }
algoritma
    gram <- kg * 1000
    ons <- gram / 100
    pon <- gram / 500
endprocedure

algoritma
    input(kg)
    konversiBerat(kg, gram, ons, pon)
    output(gram, "g ", ons, " ons ", pon, " pon")
endprogram
```

---

## #3. Soal Terurut Menurun

### Deskripsi Masalah
Program mengurutkan setiap dua bilangan yang diberikan secara menurun (*descending*) menggunakan prosedur. Masukan berakhir apabila nilai $x$ dan $y$ bernilai sama.

### Pseudocode
```pascal
program TerurutMenurun
kamus
    x, y : integer

procedure mengurutkanMenurun(in/out a, b : integer)
{ I.S. terdefinisi bilangan bulat a dan b
  F.S. nilai a > b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan }
kamus
    temp : integer
algoritma
    if a < b then
        temp <- a
        a <- b
        b <- temp
    endif
endprocedure

algoritma
    input(x, y)
    while x != y do
        mengurutkanMenurun(x, y)
        output(x, " ", y)
        input(x, y)
    endwhile
endprogram
```

---

## #4. Soal Tracing

### Potongan Program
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

### Penelusuran (Tracing) Manual untuk Pilihan Parameter Formal Baris ke-1:

#### a) `in p, q : integer`
- **Mekanisme**: *Pass by value* (parameter masukan).
- **Tracing**:
  - `p` dan `q` menerima salinan nilai $m = 5$.
  - Baris 3: $p \leftarrow 5 \times 2 = 10$.
  - Baris 4: $q \leftarrow 10 + 5 = 15$.
  - Variabel $p$ dan $q$ adalah lokal dalam prosedur, nilai $m$ di program utama **tidak berubah**.
- **Output baris 13**: **`5`**

#### b) `in p : integer, in/out q : integer`
- **Mekanisme**: $p$ adalah *pass by value*, $q$ adalah *pass by reference* (merujuk ke $m$).
- **Tracing**:
  - $p$ menerima salinan nilai $5$.
  - $q$ merujuk ke alamat memori variabel $m$.
  - Baris 3: $p \leftarrow 5 \times 2 = 10$ ($m$ belum berubah).
  - Baris 4: $q \leftarrow 10 + 5 = 15$. Karena $q$ merujuk ke $m$, maka nilai $m$ di memori menjadi $15$.
- **Output baris 13**: **`15`**

#### c) `in/out p : integer, in q : integer`
- **Mekanisme**: $p$ adalah *pass by reference* (merujuk ke $m$), $q$ adalah *pass by value*.
- **Tracing**:
  - $p$ merujuk ke alamat memori variabel $m$.
  - $q$ menerima salinan nilai awal $5$.
  - Baris 3: $p \leftarrow 5 \times 2 = 10$. Karena $p$ merujuk ke $m$, nilai $m$ di memori menjadi $10$.
  - Baris 4: $q \leftarrow 10 + 5 = 15$. Karena $q$ lokal (*in*), perubahannya tidak memengaruhi $m$.
  - Nilai $m$ tetap $10$.
- **Output baris 13**: **`10`**

#### d) `in/out p, q : integer`
- **Mekanisme**: Keduanya *pass by reference* (*aliasing*, keduanya menunjuk ke $m$).
- **Tracing**:
  - $p$ dan $q$ merujuk ke variabel yang sama $m$. Nilai awal $m = 5$.
  - Baris 3: $p \leftarrow 5 \times 2 = 10$. Nilai $m$ menjadi $10$, sehingga $q$ otomatis ikut bernilai $10$.
  - Baris 4: $q \leftarrow 10 + 10 = 20$. Nilai $m$ diperbarui menjadi $20$.
- **Output baris 13**: **`20`**

### Tabel Ringkasan Jawaban Baris 13
| Pilihan Parameter Formal | Nilai `output(m)` di Baris 13 |
|---|:---:|
| **a) in p, q : integer** | **5** |
| **b) in p : integer, in/out q : integer** | **15** |
| **c) in/out p : integer, in q : integer** | **10** |
| **d) in/out p, q : integer** | **20** |
