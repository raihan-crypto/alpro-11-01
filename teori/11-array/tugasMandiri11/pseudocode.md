# Tugas Rumah: Tipe Bentukan dan Array (Pekan 11)
**Mata Kuliah**: Algoritma Pemrograman (CDK1GAB4)

Dokumentasi lengkap program tipe bentukan (*struct*) dan array dalam bahasa Go beserta notasi *pseudocode* untuk soal-soal tugas individu pekan 11.

---

## #1. Soal Titik Tengah

### Deskripsi Masalah
Menghitung titik tengah antara dua buah titik $P_1(x_1, y_1)$ dan $P_2(x_2, y_2)$ menggunakan rumus:
$$\text{mid} = \left(\frac{x_1 + x_2}{2}, \frac{y_1 + y_2}{2}\right)$$

### Pseudocode
```pascal
program TitikTengah
kamus
    type titik < x, y : real >
    p1, p2, mid : titik

function tengah(P1, P2 : titik) -> titik
{ diterima nilai sumbu dari titik P1 dan P2, untuk mengembalikan
  titik tengah dari P1 dan P2 }
kamus
    hasil : titik
algoritma
    hasil.x <- (P1.x + P2.x) / 2
    hasil.y <- (P1.y + P2.y) / 2
    return hasil
endfunction

algoritma
    input(p1.x, p1.y, p2.x, p2.y)
    mid <- tengah(p1, p2)
    output(mid.x, " ", mid.y)
endprogram
```

---

## #2. Soal Lingkaran

### Deskripsi Masalah
Menyimpan data lingkaran yang memiliki properti radius, warna (*color*), dan properti geometris (`geoCircle`: area dan circumference). Menggunakan $\pi = 3.14$, hitung luas dan keliling melalui prosedur `isiData` dan `hitung`.

### Pseudocode
```pascal
program SoalLingkaran
kamus
    constant pi : real = 3.14
    type geoCircle < area, circumference : real >
    type circle < radius : real,
                  color : string,
                  property : geoCircle >
    c : circle

procedure isiData(in/out lingkaran : circle)
{ I.S. data lingkaran telah siap pada piranti masukan (radius dan color)
  F.S. radius dan color dari lingkaran telah terisi dari masukan }
algoritma
    input(lingkaran.radius, lingkaran.color)
endprocedure

procedure hitung(in/out lingkaran : circle)
{ I.S. terdefinisi data lingkaran (radius dan color)
  F.S. area dan circumference dari lingkaran berisi luas dan keliling dari lingkaran }
algoritma
    lingkaran.property.area <- pi * lingkaran.radius * lingkaran.radius
    lingkaran.property.circumference <- 2 * pi * lingkaran.radius
endprocedure

algoritma
    isiData(c)
    hitung(c)
    output(c.property.area, " ", c.property.circumference)
endprogram
```

---

## #3. Soal Larik Zigzag

### Deskripsi Masalah
1. Mendeklarasikan tipe array of integer berkapasitas 128 (`tabInt`).
2. Prosedur untuk pengisian array sebanyak $n$ bilangan.
3. Prosedur untuk membalik (*reverse*) urutan elemen array.
4. Fungsi untuk mengecek apakah array memiliki pola zigzag (elemen berselang-seling naik-turun-naik atau turun-naik-turun).

### Pseudocode
```pascal
program LarikZigzag
kamus
    constant MAX : integer = 128
    type tabInt : array [0..127] of integer
    arr : tabInt
    n, i : integer

procedure isiArray(in/out t : tabInt, in n : integer)
{ I.S. terdefinisi bilangan n
  F.S. array t terisi sejumlah n data bilangan bulat dari piranti masukan }
kamus
    i : integer
algoritma
    for i <- 0 to n - 1 do
        input(t[i])
    endfor
endprocedure

procedure balikArray(in/out t : tabInt, in n : integer)
{ I.S. terdefinisi array t berisi n elemen
  F.S. urutan elemen pada array t terbalik (reverse) }
kamus
    i, temp : integer
algoritma
    for i <- 0 to (n div 2) - 1 do
        temp <- t[i]
        t[i] <- t[n - 1 - i]
        t[n - 1 - i] <- temp
    endfor
endprocedure

function isZigzag(t : tabInt, n : integer) -> boolean
{ Diberikan array t berukuran n, mengembalikan true jika t membentuk pola zigzag,
  yaitu setiap elemen berselang-seling lebih besar dan lebih kecil dari tetangganya }
kamus
    i : integer
    isPeak, isValley : boolean
algoritma
    if n <= 1 then
        return true
    endif
    if n = 2 then
        return t[0] != t[1]
    endif
    for i <- 1 to n - 2 do
        isPeak <- (t[i] > t[i - 1]) and (t[i] > t[i + 1])
        isValley <- (t[i] < t[i - 1]) and (t[i] < t[i + 1])
        if not (isPeak or isValley) then
            return false
        endif
    endfor
    return true
endfunction

algoritma
    input(n)
    isiArray(arr, n)
    output(isZigzag(arr, n))
    balikArray(arr, n)
    for i <- 0 to n - 1 do
        output(arr[i], " ")
    endfor
endprogram
```

---

## #4. Soal Nilai Ujian

### Deskripsi Masalah
Menyimpan nilai ujian dari 2 kelas ke dalam array `tabNilai` (kapasitas 100) dan menentukan nilai tertinggi masing-masing kelas. Input per baris berakhir ketika ditemukan nilai negatif.

### Pseudocode
```pascal
program NilaiUjian
kamus
    constant MAX : integer = 100
    type tabNilai < array [1..100] of integer >
    kelasA, kelasB : tabNilai
    nA, nB : integer

procedure inputData(in/out t : tabNilai, out n : integer)
{ I.S. data nilai suatu kelas telah siap pada piranti masukan
  F.S. t berisi n data nilai suatu kelas, berakhir jika nilai negatif }
kamus
    val : integer
algoritma
    n <- 0
    input(val)
    while val >= 0 and n < MAX do
        t[n] <- val
        n <- n + 1
        input(val)
    endwhile
endprocedure

function tertinggi(t : tabNilai, n : integer) -> integer
{ diberikan array t yang berisi n data nilai, untuk mengembalikan
  nilai tertinggi }
kamus
    max, i : integer
algoritma
    max <- t[0]
    for i <- 1 to n - 1 do
        if t[i] > max then
            max <- t[i]
        endif
    endfor
    return max
endfunction

algoritma
    inputData(kelasA, nA)
    inputData(kelasB, nB)
    output(tertinggi(kelasA, nA))
    output(tertinggi(kelasB, nB))
endprogram
```

---

## #5. Soal Buku (1)

### Deskripsi Masalah
a. Tipe bentukan `buku` untuk menyimpan data buku (kode buku, judul buku, nama penerbit, dan tahun terbit).  
b. Tipe array `tabBuku` dengan kapasitas 500 buku.  
c. Melengkapi subprogram:  
- `procedure tambahBuku(in/out T : tabBuku, in/out N : integer, in b : buku)`  
- `procedure cetak(in T : tabBuku, N : integer, X : string)`  

### Pseudocode
```pascal
program TokoBuku1
kamus
    constant MAX : integer = 500
    type buku < kode : string,
                judul : string,
                penerbit : string,
                tahunTerbit : integer >
    type tabBuku : array [0..499] of buku
    T : tabBuku
    N : integer
    cariPenerbit : string

procedure tambahBuku(in/out T : tabBuku, in/out N : integer, in b : buku)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku
  F.S. array T bertambah 1 buku baru, tampilkan "data penuh"
       apabila array telah penuh }
algoritma
    if N >= MAX then
        output("data penuh")
    else
        T[N] <- b
        N <- N + 1
    endif
endprocedure

procedure cetak(in T : tabBuku, in N : integer, in X : string)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku, dan string X
  F.S. menampilkan data buku yang diterbitkan oleh penerbit X }
kamus
    i : integer
algoritma
    for i <- 0 to N - 1 do
        if T[i].penerbit = X then
            output("Kode: ", T[i].kode, ", Judul: ", T[i].judul, ", Penerbit: ", T[i].penerbit, ", Tahun: ", T[i].tahunTerbit)
        endif
    endfor
endprocedure

algoritma
    N <- 0
    input(cariPenerbit)
    cetak(T, N, cariPenerbit)
endprogram
```

---

## #5. Soal Buku (2)

### Deskripsi Masalah
d. Membuat main program berdasarkan poin e dan f.  
e. Menambahkan 10 data buku (menggunakan looping dengan 10 iterasi dan data dummy/sembarang).  
f. Menampilkan data buku pada penerbit tertentu (misalnya pada contoh Gramedia).  

### Pseudocode
```pascal
program TokoBuku2
kamus
    constant MAX : integer = 500
    type buku < kode : string,
                judul : string,
                penerbit : string,
                tahunTerbit : integer >
    type tabBuku : array [0..499] of buku
    T : tabBuku
    N, i : integer
    cariPenerbit : string
    dummyBuku : array [0..9] of buku

procedure tambahBuku(in/out T : tabBuku, in/out N : integer, in b : buku)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku
  F.S. array T bertambah 1 buku baru, tampilkan "data penuh"
       apabila array telah penuh }
algoritma
    if N >= MAX then
        output("data penuh")
    else
        T[N] <- b
        N <- N + 1
    endif
endprocedure

procedure cetak(in T : tabBuku, in N : integer, in X : string)
{ I.S. terdefinisi array T yang berisi data sejumlah N buku, dan string X
  F.S. menampilkan data buku yang diterbitkan oleh penerbit X }
kamus
    i : integer
algoritma
    for i <- 0 to N - 1 do
        if T[i].penerbit = X then
            output("Kode: ", T[i].kode, ", Judul: ", T[i].judul, ", Penerbit: ", T[i].penerbit, ", Tahun: ", T[i].tahunTerbit)
        endif
    endfor
endprocedure

algoritma
    N <- 0
    for i <- 0 to 9 do
        tambahBuku(T, N, dummyBuku[i])
    endfor
    cariPenerbit <- "Gramedia"
    cetak(T, N, cariPenerbit)
endprogram
```
