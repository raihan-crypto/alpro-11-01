package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	tarifReguler  = 5000.0
	tarifEkspres  = 8000.0
	minimumBerat  = 0.1
	maksimumBerat = 100.0
)

type Transaksi struct {
	ID, Nama, Telepon    string
	Berat                float64
	Layanan              int
	Biaya, Diskon, Total float64
}

type Aplikasi struct {
	reader       *bufio.Reader
	transaksi    []Transaksi
	nomorBerikut int
}

var errBatal = errors.New("input dibatalkan")
var errEOF = errors.New("input berakhir")

func main() {
	app := &Aplikasi{reader: bufio.NewReader(os.Stdin), nomorBerikut: 1}
	fmt.Println("==============================================")
	fmt.Println("              SISTEM LAUNDRY GO")
	fmt.Println("==============================================")
	fmt.Println("Catatan: data transaksi hanya tersimpan selama program berjalan.")
	if err := app.jalankan(); err != nil && !errors.Is(err, errEOF) {
		fmt.Println("Program dihentikan:", err)
	}
	fmt.Println("\nProgram laundry selesai. Terima kasih!")
}

func (a *Aplikasi) bacaInput(prompt string) (string, error) {
	fmt.Print(prompt)
	input, err := a.reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if errors.Is(err, io.EOF) && strings.TrimSpace(input) == "" {
		return "", errEOF
	}
	return strings.TrimSpace(input), nil
}

func (a *Aplikasi) jalankan() error {
	for {
		fmt.Println("\n=============== MENU UTAMA ===============")
		fmt.Println("1. Buat transaksi\n2. Lihat transaksi\n3. Cari nota\n4. Rekap\n5. Keluar")
		pilihan, err := a.bacaInput("Pilih menu (1-5): ")
		if err != nil {
			return err
		}
		switch pilihan {
		case "1":
			if err := a.buatTransaksi(); errors.Is(err, errEOF) {
				return err
			}
		case "2":
			a.lihatTransaksi()
		case "3":
			if err := a.cariNota(); errors.Is(err, errEOF) {
				return err
			}
		case "4":
			a.tampilkanRekap()
		case "5":
			if len(a.transaksi) > 0 {
				jawab, err := a.bacaInput("Keluar? Data transaksi sesi ini akan hilang. (y/t): ")
				if err != nil {
					return err
				}
				if !strings.EqualFold(jawab, "y") {
					fmt.Println("Tetap di menu utama.")
					continue
				}
			}
			return nil
		default:
			fmt.Println("Pilihan tidak tersedia. Masukkan angka 1 sampai 5.")
		}
	}
}

func (a *Aplikasi) buatTransaksi() error {
	fmt.Println("\n--- TRANSAKSI BARU --- (ketik x pada prompt untuk batal)")
	nama, err := a.inputWajib("Nama pelanggan")
	if err != nil {
		return a.tanganiBatal(err)
	}
	telepon, err := a.bacaInputBisaBatal("Nomor telepon (opsional): ")
	if err != nil {
		return a.tanganiBatal(err)
	}
	var berat float64
	for {
		input, err := a.bacaInputBisaBatal("Berat dalam kg (mis. 2.5): ")
		if err != nil {
			return a.tanganiBatal(err)
		}
		berat, err = strconv.ParseFloat(strings.ReplaceAll(input, ",", "."), 64)
		if err == nil && berat >= minimumBerat && berat <= maksimumBerat {
			break
		}
		fmt.Printf("Berat harus antara %.1f dan %.0f kg. Contoh: 2.5.\n", minimumBerat, maksimumBerat)
	}
	var layanan int
	for {
		fmt.Println("1. Reguler (Rp5.000/kg)\n2. Ekspres (Rp8.000/kg)")
		input, err := a.bacaInputBisaBatal("Pilih layanan (1/2): ")
		if err != nil {
			return a.tanganiBatal(err)
		}
		layanan, err = strconv.Atoi(input)
		if err == nil && (layanan == 1 || layanan == 2) {
			break
		}
		fmt.Println("Masukkan 1 untuk Reguler atau 2 untuk Ekspres.")
	}
	tarif := tarifReguler
	if layanan == 2 {
		tarif = tarifEkspres
	}
	biaya := berat * tarif
	diskon := 0.0
	if berat >= 10 {
		diskon = biaya * 0.10
	}
	tx := Transaksi{ID: fmt.Sprintf("TRX-%04d", a.nomorBerikut), Nama: nama, Telepon: telepon, Berat: berat, Layanan: layanan, Biaya: biaya, Diskon: diskon, Total: biaya - diskon}
	for {
		a.cetakNota(tx)
		jawab, err := a.bacaInput("Simpan nota? (y=ya / u=ubah / b=batal): ")
		if err != nil {
			return err
		}
		if strings.EqualFold(jawab, "y") {
			a.transaksi = append(a.transaksi, tx)
			a.nomorBerikut++
			fmt.Println("Transaksi tersimpan dengan ID", tx.ID)
			return nil
		}
		if strings.EqualFold(jawab, "b") {
			fmt.Println("Transaksi dibatalkan.")
			return nil
		}
		if strings.EqualFold(jawab, "u") {
			tx, err = a.ubahTransaksiBelumSimpan(tx)
			if err != nil {
				return a.tanganiBatal(err)
			}
			continue
		}
		fmt.Println("Masukkan y untuk simpan, u untuk ubah, atau b untuk batal.")
	}
}

func (a *Aplikasi) tanganiBatal(err error) error {
	if errors.Is(err, errBatal) {
		fmt.Println("Transaksi dibatalkan.")
		return nil
	}
	return err
}

func (a *Aplikasi) bacaInputBisaBatal(prompt string) (string, error) {
	input, err := a.bacaInput(prompt + "(x untuk batal): ")
	if err != nil {
		return "", err
	}
	if strings.EqualFold(input, "x") {
		return "", errBatal
	}
	return input, nil
}

func (a *Aplikasi) ubahTransaksiBelumSimpan(tx Transaksi) (Transaksi, error) {
	fmt.Println("Kosongkan kolom untuk mempertahankan nilai saat ini; x membatalkan transaksi.")
	nama, err := a.bacaInputBisaBatal(fmt.Sprintf("Nama [%s]: ", tx.Nama))
	if err != nil {
		return tx, err
	}
	if nama != "" {
		tx.Nama = nama
	}

	telepon, err := a.bacaInputBisaBatal(fmt.Sprintf("Telepon [%s]: ", tx.Telepon))
	if err != nil {
		return tx, err
	}
	if telepon != "" {
		tx.Telepon = telepon
	}

	for {
		input, err := a.bacaInputBisaBatal(fmt.Sprintf("Berat kg [%.2f]: ", tx.Berat))
		if err != nil {
			return tx, err
		}
		if input == "" {
			break
		}
		berat, parseErr := strconv.ParseFloat(strings.ReplaceAll(input, ",", "."), 64)
		if parseErr == nil && berat >= minimumBerat && berat <= maksimumBerat {
			tx.Berat = berat
			break
		}
		fmt.Printf("Berat harus antara %.1f dan %.0f kg.\n", minimumBerat, maksimumBerat)
	}
	for {
		input, err := a.bacaInputBisaBatal(fmt.Sprintf("Layanan 1=Reguler, 2=Ekspres [%d]: ", tx.Layanan))
		if err != nil {
			return tx, err
		}
		if input == "" {
			break
		}
		layanan, parseErr := strconv.Atoi(input)
		if parseErr == nil && (layanan == 1 || layanan == 2) {
			tx.Layanan = layanan
			break
		}
		fmt.Println("Masukkan 1 atau 2, atau kosongkan untuk mempertahankan layanan.")
	}
	tarif := tarifReguler
	if tx.Layanan == 2 {
		tarif = tarifEkspres
	}
	tx.Biaya = tx.Berat * tarif
	tx.Diskon = 0
	if tx.Berat >= 10 {
		tx.Diskon = tx.Biaya * 0.10
	}
	tx.Total = tx.Biaya - tx.Diskon
	return tx, nil
}

func (a *Aplikasi) inputWajib(label string) (string, error) {
	for {
		v, err := a.bacaInput(label + " (x untuk batal): ")
		if err != nil {
			return "", err
		}
		if strings.EqualFold(v, "x") {
			return "", errBatal
		}
		if v != "" {
			return v, nil
		}
		fmt.Println("Nama tidak boleh kosong.")
	}
}

func (a *Aplikasi) cetakNota(t Transaksi) {
	layanan := "Reguler"
	if t.Layanan == 2 {
		layanan = "Ekspres"
	}
	fmt.Println("\n================ NOTA ================")
	fmt.Printf("ID transaksi : %s\nPelanggan    : %s\n", t.ID, t.Nama)
	if t.Telepon != "" {
		fmt.Println("Telepon      :", t.Telepon)
	}
	fmt.Printf("Berat        : %.2f kg\nLayanan      : %s\nBiaya        : Rp%.2f\nDiskon       : Rp%.2f\nTotal bayar  : Rp%.2f\n", t.Berat, layanan, t.Biaya, t.Diskon, t.Total)
	fmt.Println("=======================================")
}

func (a *Aplikasi) lihatTransaksi() {
	if len(a.transaksi) == 0 {
		fmt.Println("Belum ada transaksi. Pilih menu 1 untuk membuat transaksi.")
		return
	}
	fmt.Println("\nID       | Pelanggan                  | Berat  | Layanan | Total")
	for _, t := range a.transaksi {
		layanan := "Reguler"
		if t.Layanan == 2 {
			layanan = "Ekspres"
		}
		fmt.Printf("%-8s | %-26s | %5.2f | %-7s | Rp%.2f\n", t.ID, t.Nama, t.Berat, layanan, t.Total)
	}
}

func (a *Aplikasi) cariNota() error {
	if len(a.transaksi) == 0 {
		fmt.Println("Belum ada nota untuk dicari.")
		return nil
	}
	q, err := a.bacaInput("Cari berdasarkan ID atau nama (x untuk kembali): ")
	if err != nil {
		return err
	}
	if strings.EqualFold(q, "x") {
		return nil
	}
	if strings.TrimSpace(q) == "" {
		fmt.Println("Kata kunci pencarian tidak boleh kosong.")
		return nil
	}
	jumlah := 0
	for _, t := range a.transaksi {
		if strings.Contains(strings.ToLower(t.ID), strings.ToLower(q)) || strings.Contains(strings.ToLower(t.Nama), strings.ToLower(q)) {
			a.cetakNota(t)
			jumlah++
		}
	}
	if jumlah == 0 {
		fmt.Println("Tidak ada nota yang cocok dengan", q)
	} else {
		fmt.Printf("Ditemukan %d nota.\n", jumlah)
	}
	return nil
}

func (a *Aplikasi) tampilkanRekap() {
	if len(a.transaksi) == 0 {
		fmt.Println("Belum ada transaksi untuk direkap.")
		return
	}
	var berat, pendapatan, diskon float64
	for _, t := range a.transaksi {
		berat += t.Berat
		pendapatan += t.Total
		diskon += t.Diskon
	}
	fmt.Println("\n=============== REKAP ===============")
	fmt.Printf("Jumlah transaksi : %d\nTotal berat      : %.2f kg\nTotal diskon     : Rp%.2f\nTotal pemasukan  : Rp%.2f\n", len(a.transaksi), berat, diskon, pendapatan)
	fmt.Println("=====================================")
}
