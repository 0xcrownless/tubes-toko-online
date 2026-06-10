package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const MAX_DATA int = 100

type Barang struct {
	ID    string
	Nama  string
	Harga int
	Stok  int
}

type Pembeli struct {
	ID     string
	Nama   string
	Alamat string
}

type Transaksi struct {
	ID          string
	IDPembeli   string
	IDBarang    string
	Jumlah      int
	HargaSatuan int
	Total       int
	Status      string
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var dataBarang [MAX_DATA]Barang
	var dataPembeli [MAX_DATA]Pembeli
	var dataTransaksi [MAX_DATA]Transaksi

	jumlahBarang := 0
	jumlahPembeli := 0
	jumlahTransaksi := 0

	menuUtama(
		reader,
		&dataBarang,
		&jumlahBarang,
		&dataPembeli,
		&jumlahPembeli,
		&dataTransaksi,
		&jumlahTransaksi,
	)
}

// menuUtama menampilkan pilihan utama aplikasi.
// I.S. Seluruh array data, jumlah data, dan reader tersedia.
// F.S. Submenu dijalankan sesuai pilihan sampai pengguna memilih keluar.
func menuUtama(
	reader *bufio.Reader,
	dataBarang *[MAX_DATA]Barang,
	jumlahBarang *int,
	dataPembeli *[MAX_DATA]Pembeli,
	jumlahPembeli *int,
	dataTransaksi *[MAX_DATA]Transaksi,
	jumlahTransaksi *int,
) {
	selesai := false

	for !selesai {
		fmt.Println("========================================")
		fmt.Println("       APLIKASI TOKO ONLINE")
		fmt.Println("========================================")
		fmt.Println("1. Kelola Barang")
		fmt.Println("2. Kelola Pembeli")
		fmt.Println("3. Kelola Transaksi")
		fmt.Println("4. Total Pendapatan")
		fmt.Println("0. Keluar")
		fmt.Println("========================================")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			menuBarang(reader, dataBarang, jumlahBarang, *dataTransaksi, *jumlahTransaksi)
		} else if pilihan == 2 {
			menuPembeli(reader, dataPembeli, jumlahPembeli, *dataTransaksi, *jumlahTransaksi)
		} else if pilihan == 3 {
			menuTransaksi(
				reader,
				dataBarang,
				jumlahBarang,
				dataPembeli,
				jumlahPembeli,
				dataTransaksi,
				jumlahTransaksi,
			)
		} else if pilihan == 4 {
			totalPendapatan := hitungTotalPendapatan(*dataTransaksi, *jumlahTransaksi)
			fmt.Printf("Total pendapatan toko: Rp%d\n", totalPendapatan)
		} else if pilihan == 0 {
			selesai = true
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
		fmt.Println()
	}
}

// menuBarang menampilkan submenu pengelolaan barang.
// I.S. Array barang, jumlah barang, dan data transaksi tersedia.
// F.S. Proses barang dijalankan sesuai pilihan pengguna.
func menuBarang(
	reader *bufio.Reader,
	dataBarang *[MAX_DATA]Barang,
	jumlahBarang *int,
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
) {
	selesai := false

	for !selesai {
		fmt.Println("========================================")
		fmt.Println("             MENU BARANG")
		fmt.Println("========================================")
		fmt.Println("1. Tambah Barang")
		fmt.Println("2. Edit Barang")
		fmt.Println("3. Hapus Barang")
		fmt.Println("4. Tampilkan Semua Barang")
		fmt.Println("5. Cari Barang")
		fmt.Println("6. Urutkan Barang")
		fmt.Println("0. Kembali ke Menu Utama")
		fmt.Println("========================================")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			tambahBarang(reader, dataBarang, jumlahBarang)
		} else if pilihan == 2 {
			editBarang(reader, dataBarang, *jumlahBarang)
		} else if pilihan == 3 {
			hapusBarang(reader, dataBarang, jumlahBarang, dataTransaksi, jumlahTransaksi)
		} else if pilihan == 4 {
			tampilkanBarang(*dataBarang, *jumlahBarang)
		} else if pilihan == 5 {
			cariBarang(reader, *dataBarang, *jumlahBarang)
		} else if pilihan == 6 {
			urutkanBarang(reader, *dataBarang, *jumlahBarang)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
		fmt.Println()
	}
}

// menuPembeli menampilkan submenu pengelolaan pembeli.
// I.S. Array pembeli, jumlah pembeli, dan data transaksi tersedia.
// F.S. Proses pembeli dijalankan sesuai pilihan pengguna.
func menuPembeli(
	reader *bufio.Reader,
	dataPembeli *[MAX_DATA]Pembeli,
	jumlahPembeli *int,
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
) {
	selesai := false

	for !selesai {
		fmt.Println("========================================")
		fmt.Println("            MENU PEMBELI")
		fmt.Println("========================================")
		fmt.Println("1. Tambah Pembeli")
		fmt.Println("2. Edit Pembeli")
		fmt.Println("3. Hapus Pembeli")
		fmt.Println("4. Tampilkan Semua Pembeli")
		fmt.Println("5. Cari Pembeli")
		fmt.Println("0. Kembali ke Menu Utama")
		fmt.Println("========================================")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			tambahPembeli(reader, dataPembeli, jumlahPembeli)
		} else if pilihan == 2 {
			editPembeli(reader, dataPembeli, *jumlahPembeli)
		} else if pilihan == 3 {
			hapusPembeli(reader, dataPembeli, jumlahPembeli, dataTransaksi, jumlahTransaksi)
		} else if pilihan == 4 {
			tampilkanPembeli(*dataPembeli, *jumlahPembeli)
		} else if pilihan == 5 {
			cariPembeli(reader, *dataPembeli, *jumlahPembeli)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
		fmt.Println()
	}
}

// menuTransaksi menampilkan submenu transaksi penjualan.
// I.S. Array barang, pembeli, transaksi, dan jumlah masing-masing data tersedia.
// F.S. Proses transaksi dijalankan sesuai pilihan pengguna.
func menuTransaksi(
	reader *bufio.Reader,
	dataBarang *[MAX_DATA]Barang,
	jumlahBarang *int,
	dataPembeli *[MAX_DATA]Pembeli,
	jumlahPembeli *int,
	dataTransaksi *[MAX_DATA]Transaksi,
	jumlahTransaksi *int,
) {
	selesai := false

	for !selesai {
		fmt.Println("========================================")
		fmt.Println("           MENU TRANSAKSI")
		fmt.Println("========================================")
		fmt.Println("1. Tambah Transaksi")
		fmt.Println("2. Tampilkan Semua Transaksi")
		fmt.Println("3. Setujui Transaksi")
		fmt.Println("0. Kembali ke Menu Utama")
		fmt.Println("========================================")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			tambahTransaksi(reader, dataTransaksi, jumlahTransaksi, *dataPembeli, *jumlahPembeli, *dataBarang, *jumlahBarang)
		} else if pilihan == 2 {
			tampilkanTransaksi(*dataTransaksi, *jumlahTransaksi)
		} else if pilihan == 3 {
			setujuiTransaksi(reader, dataTransaksi, *jumlahTransaksi, dataBarang, *jumlahBarang)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
		fmt.Println()
	}
}

// tambahBarang digunakan untuk menambahkan barang baru.
// I.S. Array barang dan jumlah barang tersedia.
// F.S. Barang baru ditambahkan apabila input valid.
func tambahBarang(reader *bufio.Reader, dataBarang *[MAX_DATA]Barang, jumlahBarang *int) {
	if *jumlahBarang >= MAX_DATA {
		fmt.Println("Data barang penuh, barang tidak dapat ditambahkan.")
	} else {
		id := bacaString(reader, "ID barang: ")
		nama := bacaString(reader, "Nama barang: ")
		harga := bacaInt(reader, "Harga barang: ")
		stok := bacaInt(reader, "Stok barang: ")

		indeks := binarySearchBarang(*dataBarang, *jumlahBarang, id)

		if id == "" {
			fmt.Println("ID barang tidak boleh kosong.")
		} else if indeks != -1 {
			fmt.Println("ID barang sudah digunakan.")
		} else if nama == "" {
			fmt.Println("Nama barang tidak boleh kosong.")
		} else if harga < 0 {
			fmt.Println("Harga barang tidak boleh negatif.")
		} else if stok < 0 {
			fmt.Println("Stok barang tidak boleh negatif.")
		} else {
			barangBaru := Barang{
				ID:    id,
				Nama:  nama,
				Harga: harga,
				Stok:  stok,
			}
			posisi := cariPosisiSisipBarang(*dataBarang, *jumlahBarang, id)
			i := *jumlahBarang
			for i > posisi {
				dataBarang[i] = dataBarang[i-1]
				i = i - 1
			}
			dataBarang[posisi] = barangBaru
			*jumlahBarang = *jumlahBarang + 1
			fmt.Println("Barang berhasil ditambahkan.")
		}
	}
}

// editBarang digunakan untuk mengubah nama, harga, dan stok barang.
// I.S. Array barang terurut berdasarkan ID dan jumlah barang tersedia.
// F.S. Data barang diubah apabila ID ditemukan dan input valid.
func editBarang(reader *bufio.Reader, dataBarang *[MAX_DATA]Barang, jumlahBarang int) {
	id := bacaString(reader, "ID barang yang diedit: ")
	indeks := binarySearchBarang(*dataBarang, jumlahBarang, id)

	if indeks == -1 {
		fmt.Println("Barang tidak ditemukan.")
	} else {
		nama := bacaString(reader, "Nama barang baru: ")
		harga := bacaInt(reader, "Harga barang baru: ")
		stok := bacaInt(reader, "Stok barang baru: ")

		if nama == "" {
			fmt.Println("Nama barang tidak boleh kosong.")
		} else if harga < 0 {
			fmt.Println("Harga barang tidak boleh negatif.")
		} else if stok < 0 {
			fmt.Println("Stok barang tidak boleh negatif.")
		} else {
			dataBarang[indeks].Nama = nama
			dataBarang[indeks].Harga = harga
			dataBarang[indeks].Stok = stok
			fmt.Println("Barang berhasil diedit.")
		}
	}
}

// hapusBarang digunakan untuk menghapus barang berdasarkan ID.
// I.S. Array barang, jumlah barang, dan data transaksi tersedia.
// F.S. Barang dihapus apabila ditemukan dan belum pernah dipakai transaksi.
func hapusBarang(
	reader *bufio.Reader,
	dataBarang *[MAX_DATA]Barang,
	jumlahBarang *int,
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
) {
	id := bacaString(reader, "ID barang yang dihapus: ")
	indeks := binarySearchBarang(*dataBarang, *jumlahBarang, id)

	if indeks == -1 {
		fmt.Println("Barang tidak ditemukan.")
	} else if barangDigunakanTransaksi(dataTransaksi, jumlahTransaksi, id) {
		fmt.Println("Barang tidak dapat dihapus karena pernah digunakan dalam transaksi.")
	} else {
		i := indeks
		for i < *jumlahBarang-1 {
			dataBarang[i] = dataBarang[i+1]
			i = i + 1
		}
		*jumlahBarang = *jumlahBarang - 1
		dataBarang[*jumlahBarang] = Barang{}
		fmt.Println("Barang berhasil dihapus.")
	}
}

// tampilkanBarang menampilkan seluruh data barang.
// I.S. Array barang dan jumlah barang tersedia.
// F.S. Seluruh data barang ditampilkan dalam tabel.
func tampilkanBarang(dataBarang [MAX_DATA]Barang, jumlahBarang int) {
	if jumlahBarang == 0 {
		fmt.Println("Data barang masih kosong.")
	} else {
		fmt.Println("----------------------------------------------------------")
		fmt.Printf("%-8s %-28s %12s %12s\n", "ID", "Nama", "Harga", "Stok")
		fmt.Println("----------------------------------------------------------")
		i := 0
		for i < jumlahBarang {
			fmt.Printf("%-8s %-28s %12d %12d\n",
				dataBarang[i].ID,
				dataBarang[i].Nama,
				dataBarang[i].Harga,
				dataBarang[i].Stok,
			)
			i = i + 1
		}
		fmt.Println("----------------------------------------------------------")
	}
}

// cariBarang menyediakan pencarian barang berdasarkan ID atau nama.
// I.S. Array barang terurut berdasarkan ID dan jumlah barang tersedia.
// F.S. Hasil pencarian barang ditampilkan.
func cariBarang(reader *bufio.Reader, dataBarang [MAX_DATA]Barang, jumlahBarang int) {
	selesai := false

	for !selesai {
		fmt.Println("1. Cari berdasarkan ID")
		fmt.Println("2. Cari berdasarkan nama")
		fmt.Println("0. Kembali")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			id := bacaString(reader, "ID barang: ")
			indeks := binarySearchBarang(dataBarang, jumlahBarang, id)
			if indeks == -1 {
				fmt.Println("Barang tidak ditemukan.")
			} else {
				fmt.Println("----------------------------------------------------------")
				fmt.Printf("%-8s %-28s %12s %12s\n", "ID", "Nama", "Harga", "Stok")
				fmt.Println("----------------------------------------------------------")
				fmt.Printf("%-8s %-28s %12d %12d\n",
					dataBarang[indeks].ID,
					dataBarang[indeks].Nama,
					dataBarang[indeks].Harga,
					dataBarang[indeks].Stok,
				)
				fmt.Println("----------------------------------------------------------")
			}
		} else if pilihan == 2 {
			kataKunci := bacaString(reader, "Nama barang: ")
			sequentialSearchBarang(dataBarang, jumlahBarang, kataKunci)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// urutkanBarang menampilkan data barang yang sudah diurutkan sesuai pilihan.
// I.S. Array barang utama dan jumlah barang tersedia.
// F.S. Array sementara diurutkan dan ditampilkan tanpa mengubah array utama.
func urutkanBarang(reader *bufio.Reader, dataBarang [MAX_DATA]Barang, jumlahBarang int) {
	selesai := false

	for !selesai {
		fmt.Println("1. Stok ascending")
		fmt.Println("2. Stok descending")
		fmt.Println("3. Harga ascending")
		fmt.Println("4. Harga descending")
		fmt.Println("0. Kembali")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			dataSementara := salinDataBarang(dataBarang, jumlahBarang)
			selectionSortStok(&dataSementara, jumlahBarang, true)
			tampilkanBarang(dataSementara, jumlahBarang)
		} else if pilihan == 2 {
			dataSementara := salinDataBarang(dataBarang, jumlahBarang)
			selectionSortStok(&dataSementara, jumlahBarang, false)
			tampilkanBarang(dataSementara, jumlahBarang)
		} else if pilihan == 3 {
			dataSementara := salinDataBarang(dataBarang, jumlahBarang)
			insertionSortHarga(&dataSementara, jumlahBarang, true)
			tampilkanBarang(dataSementara, jumlahBarang)
		} else if pilihan == 4 {
			dataSementara := salinDataBarang(dataBarang, jumlahBarang)
			insertionSortHarga(&dataSementara, jumlahBarang, false)
			tampilkanBarang(dataSementara, jumlahBarang)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// tambahPembeli digunakan untuk menambahkan pembeli baru.
// I.S. Array pembeli dan jumlah pembeli tersedia.
// F.S. Pembeli baru ditambahkan apabila input valid.
func tambahPembeli(reader *bufio.Reader, dataPembeli *[MAX_DATA]Pembeli, jumlahPembeli *int) {
	if *jumlahPembeli >= MAX_DATA {
		fmt.Println("Data pembeli penuh, pembeli tidak dapat ditambahkan.")
	} else {
		id := bacaString(reader, "ID pembeli: ")
		nama := bacaString(reader, "Nama pembeli: ")
		alamat := bacaString(reader, "Alamat pembeli: ")

		indeks := binarySearchPembeli(*dataPembeli, *jumlahPembeli, id)

		if id == "" {
			fmt.Println("ID pembeli tidak boleh kosong.")
		} else if indeks != -1 {
			fmt.Println("ID pembeli sudah digunakan.")
		} else if nama == "" {
			fmt.Println("Nama pembeli tidak boleh kosong.")
		} else if alamat == "" {
			fmt.Println("Alamat pembeli tidak boleh kosong.")
		} else {
			pembeliBaru := Pembeli{
				ID:     id,
				Nama:   nama,
				Alamat: alamat,
			}
			posisi := cariPosisiSisipPembeli(*dataPembeli, *jumlahPembeli, id)
			i := *jumlahPembeli
			for i > posisi {
				dataPembeli[i] = dataPembeli[i-1]
				i = i - 1
			}
			dataPembeli[posisi] = pembeliBaru
			*jumlahPembeli = *jumlahPembeli + 1
			fmt.Println("Pembeli berhasil ditambahkan.")
		}
	}
}

// editPembeli digunakan untuk mengubah nama dan alamat pembeli.
// I.S. Array pembeli terurut berdasarkan ID dan jumlah pembeli tersedia.
// F.S. Data pembeli diubah apabila ID ditemukan dan input valid.
func editPembeli(reader *bufio.Reader, dataPembeli *[MAX_DATA]Pembeli, jumlahPembeli int) {
	id := bacaString(reader, "ID pembeli yang diedit: ")
	indeks := binarySearchPembeli(*dataPembeli, jumlahPembeli, id)

	if indeks == -1 {
		fmt.Println("Pembeli tidak ditemukan.")
	} else {
		nama := bacaString(reader, "Nama pembeli baru: ")
		alamat := bacaString(reader, "Alamat pembeli baru: ")

		if nama == "" {
			fmt.Println("Nama pembeli tidak boleh kosong.")
		} else if alamat == "" {
			fmt.Println("Alamat pembeli tidak boleh kosong.")
		} else {
			dataPembeli[indeks].Nama = nama
			dataPembeli[indeks].Alamat = alamat
			fmt.Println("Pembeli berhasil diedit.")
		}
	}
}

// hapusPembeli digunakan untuk menghapus pembeli berdasarkan ID.
// I.S. Array pembeli, jumlah pembeli, dan data transaksi tersedia.
// F.S. Pembeli dihapus apabila ditemukan dan belum pernah dipakai transaksi.
func hapusPembeli(
	reader *bufio.Reader,
	dataPembeli *[MAX_DATA]Pembeli,
	jumlahPembeli *int,
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
) {
	id := bacaString(reader, "ID pembeli yang dihapus: ")
	indeks := binarySearchPembeli(*dataPembeli, *jumlahPembeli, id)

	if indeks == -1 {
		fmt.Println("Pembeli tidak ditemukan.")
	} else if pembeliDigunakanTransaksi(dataTransaksi, jumlahTransaksi, id) {
		fmt.Println("Pembeli tidak dapat dihapus karena pernah digunakan dalam transaksi.")
	} else {
		i := indeks
		for i < *jumlahPembeli-1 {
			dataPembeli[i] = dataPembeli[i+1]
			i = i + 1
		}
		*jumlahPembeli = *jumlahPembeli - 1
		dataPembeli[*jumlahPembeli] = Pembeli{}
		fmt.Println("Pembeli berhasil dihapus.")
	}
}

// tampilkanPembeli menampilkan seluruh data pembeli.
// I.S. Array pembeli dan jumlah pembeli tersedia.
// F.S. Seluruh data pembeli ditampilkan dalam tabel.
func tampilkanPembeli(dataPembeli [MAX_DATA]Pembeli, jumlahPembeli int) {
	if jumlahPembeli == 0 {
		fmt.Println("Data pembeli masih kosong.")
	} else {
		fmt.Println("----------------------------------------------------------")
		fmt.Printf("%-8s %-28s %-20s\n", "ID", "Nama", "Alamat")
		fmt.Println("----------------------------------------------------------")
		i := 0
		for i < jumlahPembeli {
			fmt.Printf("%-8s %-28s %-20s\n",
				dataPembeli[i].ID,
				dataPembeli[i].Nama,
				dataPembeli[i].Alamat,
			)
			i = i + 1
		}
		fmt.Println("----------------------------------------------------------")
	}
}

// cariPembeli menyediakan pencarian pembeli berdasarkan ID atau nama.
// I.S. Array pembeli terurut berdasarkan ID dan jumlah pembeli tersedia.
// F.S. Hasil pencarian pembeli ditampilkan.
func cariPembeli(reader *bufio.Reader, dataPembeli [MAX_DATA]Pembeli, jumlahPembeli int) {
	selesai := false

	for !selesai {
		fmt.Println("1. Cari berdasarkan ID")
		fmt.Println("2. Cari berdasarkan nama")
		fmt.Println("0. Kembali")
		pilihan := bacaInt(reader, "Pilih menu: ")

		if pilihan == 1 {
			id := bacaString(reader, "ID pembeli: ")
			indeks := binarySearchPembeli(dataPembeli, jumlahPembeli, id)
			if indeks == -1 {
				fmt.Println("Pembeli tidak ditemukan.")
			} else {
				fmt.Println("----------------------------------------------------------")
				fmt.Printf("%-8s %-28s %-20s\n", "ID", "Nama", "Alamat")
				fmt.Println("----------------------------------------------------------")
				fmt.Printf("%-8s %-28s %-20s\n",
					dataPembeli[indeks].ID,
					dataPembeli[indeks].Nama,
					dataPembeli[indeks].Alamat,
				)
				fmt.Println("----------------------------------------------------------")
			}
		} else if pilihan == 2 {
			kataKunci := bacaString(reader, "Nama pembeli: ")
			sequentialSearchPembeli(dataPembeli, jumlahPembeli, kataKunci)
		} else if pilihan == 0 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// tambahTransaksi digunakan untuk menambahkan transaksi baru berstatus PENDING.
// I.S. Array transaksi, pembeli, barang, dan jumlah masing-masing data tersedia.
// F.S. Transaksi baru ditambahkan apabila input valid.
func tambahTransaksi(
	reader *bufio.Reader,
	dataTransaksi *[MAX_DATA]Transaksi,
	jumlahTransaksi *int,
	dataPembeli [MAX_DATA]Pembeli,
	jumlahPembeli int,
	dataBarang [MAX_DATA]Barang,
	jumlahBarang int,
) {
	if *jumlahTransaksi >= MAX_DATA {
		fmt.Println("Data transaksi penuh, transaksi tidak dapat ditambahkan.")
	} else {
		id := bacaString(reader, "ID transaksi: ")
		idPembeli := bacaString(reader, "ID pembeli: ")
		idBarang := bacaString(reader, "ID barang: ")
		jumlah := bacaInt(reader, "Jumlah pembelian: ")

		indeksTransaksi := binarySearchTransaksi(*dataTransaksi, *jumlahTransaksi, id)
		indeksPembeli := binarySearchPembeli(dataPembeli, jumlahPembeli, idPembeli)
		indeksBarang := binarySearchBarang(dataBarang, jumlahBarang, idBarang)

		if id == "" {
			fmt.Println("ID transaksi tidak boleh kosong.")
		} else if indeksTransaksi != -1 {
			fmt.Println("ID transaksi sudah digunakan.")
		} else if indeksPembeli == -1 {
			fmt.Println("ID pembeli belum terdaftar.")
		} else if indeksBarang == -1 {
			fmt.Println("ID barang belum terdaftar.")
		} else if jumlah <= 0 {
			fmt.Println("Jumlah pembelian harus lebih dari 0.")
		} else {
			hargaSatuan := dataBarang[indeksBarang].Harga
			transaksiBaru := Transaksi{
				ID:          id,
				IDPembeli:   idPembeli,
				IDBarang:    idBarang,
				Jumlah:      jumlah,
				HargaSatuan: hargaSatuan,
				Total:       hargaSatuan * jumlah,
				Status:      "PENDING",
			}
			posisi := cariPosisiSisipTransaksi(*dataTransaksi, *jumlahTransaksi, id)
			i := *jumlahTransaksi
			for i > posisi {
				dataTransaksi[i] = dataTransaksi[i-1]
				i = i - 1
			}
			dataTransaksi[posisi] = transaksiBaru
			*jumlahTransaksi = *jumlahTransaksi + 1
			fmt.Println("Transaksi berhasil ditambahkan dengan status PENDING.")
		}
	}
}

// tampilkanTransaksi menampilkan seluruh data transaksi.
// I.S. Array transaksi dan jumlah transaksi tersedia.
// F.S. Seluruh data transaksi ditampilkan dalam tabel.
func tampilkanTransaksi(dataTransaksi [MAX_DATA]Transaksi, jumlahTransaksi int) {
	if jumlahTransaksi == 0 {
		fmt.Println("Data transaksi masih kosong.")
	} else {
		fmt.Println("--------------------------------------------------------------------------------")
		fmt.Printf("%-7s %-9s %-8s %8s %14s %10s %-10s\n",
			"ID",
			"Pembeli",
			"Barang",
			"Jumlah",
			"Harga Satuan",
			"Total",
			"Status",
		)
		fmt.Println("--------------------------------------------------------------------------------")
		i := 0
		for i < jumlahTransaksi {
			fmt.Printf("%-7s %-9s %-8s %8d %14d %10d %-10s\n",
				dataTransaksi[i].ID,
				dataTransaksi[i].IDPembeli,
				dataTransaksi[i].IDBarang,
				dataTransaksi[i].Jumlah,
				dataTransaksi[i].HargaSatuan,
				dataTransaksi[i].Total,
				dataTransaksi[i].Status,
			)
			i = i + 1
		}
		fmt.Println("--------------------------------------------------------------------------------")
	}
}

// setujuiTransaksi digunakan untuk menyetujui transaksi penjualan.
// I.S. Array transaksi dan barang tersedia.
// F.S. Status transaksi menjadi DISETUJUI apabila stok barang mencukupi.
func setujuiTransaksi(
	reader *bufio.Reader,
	dataTransaksi *[MAX_DATA]Transaksi,
	jumlahTransaksi int,
	dataBarang *[MAX_DATA]Barang,
	jumlahBarang int,
) {
	id := bacaString(reader, "ID transaksi yang disetujui: ")
	indeksTransaksi := binarySearchTransaksi(*dataTransaksi, jumlahTransaksi, id)

	if indeksTransaksi == -1 {
		fmt.Println("Transaksi tidak ditemukan.")
	} else if dataTransaksi[indeksTransaksi].Status == "DISETUJUI" {
		fmt.Println("Transaksi sudah disetujui dan tidak dapat disetujui ulang.")
	} else {
		idBarang := dataTransaksi[indeksTransaksi].IDBarang
		indeksBarang := binarySearchBarang(*dataBarang, jumlahBarang, idBarang)

		if indeksBarang == -1 {
			fmt.Println("Barang pada transaksi tidak ditemukan.")
		} else if dataBarang[indeksBarang].Stok < dataTransaksi[indeksTransaksi].Jumlah {
			fmt.Println("Stok barang tidak cukup. Status transaksi tetap PENDING.")
		} else {
			dataBarang[indeksBarang].Stok = dataBarang[indeksBarang].Stok - dataTransaksi[indeksTransaksi].Jumlah
			dataTransaksi[indeksTransaksi].Status = "DISETUJUI"
			fmt.Println("Transaksi berhasil disetujui.")
		}
	}
}

// hitungTotalPendapatan menghitung pendapatan dari transaksi yang disetujui.
// I.S. Array transaksi dan jumlah transaksi tersedia.
// F.S. Mengembalikan total pendapatan dari transaksi berstatus DISETUJUI.
func hitungTotalPendapatan(
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
) int {
	totalPendapatan := 0
	i := 0

	for i < jumlahTransaksi {
		if dataTransaksi[i].Status == "DISETUJUI" {
			totalPendapatan = totalPendapatan + dataTransaksi[i].Total
		}
		i = i + 1
	}

	return totalPendapatan
}

// binarySearchBarang mencari barang berdasarkan ID.
// I.S. Array barang sudah terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan indeks barang jika ditemukan, atau -1 jika tidak ditemukan.
func binarySearchBarang(
	data [MAX_DATA]Barang,
	jumlah int,
	id string,
) int {
	kiri := 0
	kanan := jumlah - 1
	hasil := -1

	for kiri <= kanan && hasil == -1 {
		tengah := (kiri + kanan) / 2
		if data[tengah].ID == id {
			hasil = tengah
		} else if id < data[tengah].ID {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	return hasil
}

// binarySearchPembeli mencari pembeli berdasarkan ID.
// I.S. Array pembeli sudah terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan indeks pembeli jika ditemukan, atau -1 jika tidak ditemukan.
func binarySearchPembeli(
	data [MAX_DATA]Pembeli,
	jumlah int,
	id string,
) int {
	kiri := 0
	kanan := jumlah - 1
	hasil := -1

	for kiri <= kanan && hasil == -1 {
		tengah := (kiri + kanan) / 2
		if data[tengah].ID == id {
			hasil = tengah
		} else if id < data[tengah].ID {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	return hasil
}

// binarySearchTransaksi mencari transaksi berdasarkan ID.
// I.S. Array transaksi sudah terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan indeks transaksi jika ditemukan, atau -1 jika tidak ditemukan.
func binarySearchTransaksi(
	data [MAX_DATA]Transaksi,
	jumlah int,
	id string,
) int {
	kiri := 0
	kanan := jumlah - 1
	hasil := -1

	for kiri <= kanan && hasil == -1 {
		tengah := (kiri + kanan) / 2
		if data[tengah].ID == id {
			hasil = tengah
		} else if id < data[tengah].ID {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	return hasil
}

// sequentialSearchBarang mencari barang berdasarkan nama.
// I.S. Array barang dan kata kunci tersedia.
// F.S. Semua barang yang namanya mengandung kata kunci ditampilkan.
func sequentialSearchBarang(
	data [MAX_DATA]Barang,
	jumlah int,
	kataKunci string,
) {
	kataKunciKecil := strings.ToLower(strings.TrimSpace(kataKunci))
	ditemukan := false

	if kataKunciKecil == "" {
		fmt.Println("Kata kunci tidak boleh kosong.")
	} else {
		i := 0
		for i < jumlah {
			namaKecil := strings.ToLower(data[i].Nama)
			if strings.Contains(namaKecil, kataKunciKecil) {
				if !ditemukan {
					fmt.Println("----------------------------------------------------------")
					fmt.Printf("%-8s %-28s %12s %12s\n", "ID", "Nama", "Harga", "Stok")
					fmt.Println("----------------------------------------------------------")
				}
				fmt.Printf("%-8s %-28s %12d %12d\n",
					data[i].ID,
					data[i].Nama,
					data[i].Harga,
					data[i].Stok,
				)
				ditemukan = true
			}
			i = i + 1
		}

		if ditemukan {
			fmt.Println("----------------------------------------------------------")
		} else {
			fmt.Println("Barang tidak ditemukan.")
		}
	}
}

// sequentialSearchPembeli mencari pembeli berdasarkan nama.
// I.S. Array pembeli dan kata kunci tersedia.
// F.S. Semua pembeli yang namanya mengandung kata kunci ditampilkan.
func sequentialSearchPembeli(
	data [MAX_DATA]Pembeli,
	jumlah int,
	kataKunci string,
) {
	kataKunciKecil := strings.ToLower(strings.TrimSpace(kataKunci))
	ditemukan := false

	if kataKunciKecil == "" {
		fmt.Println("Kata kunci tidak boleh kosong.")
	} else {
		i := 0
		for i < jumlah {
			namaKecil := strings.ToLower(data[i].Nama)
			if strings.Contains(namaKecil, kataKunciKecil) {
				if !ditemukan {
					fmt.Println("----------------------------------------------------------")
					fmt.Printf("%-8s %-28s %-20s\n", "ID", "Nama", "Alamat")
					fmt.Println("----------------------------------------------------------")
				}
				fmt.Printf("%-8s %-28s %-20s\n",
					data[i].ID,
					data[i].Nama,
					data[i].Alamat,
				)
				ditemukan = true
			}
			i = i + 1
		}

		if ditemukan {
			fmt.Println("----------------------------------------------------------")
		} else {
			fmt.Println("Pembeli tidak ditemukan.")
		}
	}
}

// selectionSortStok mengurutkan barang berdasarkan stok.
// I.S. Array barang dan jumlah data tersedia.
// F.S. Data terurut berdasarkan stok sesuai pilihan ascending atau descending.
func selectionSortStok(
	data *[MAX_DATA]Barang,
	jumlah int,
	ascending bool,
) {
	i := 0
	for i < jumlah-1 {
		posisiTerpilih := i
		j := i + 1

		for j < jumlah {
			if ascending {
				if data[j].Stok < data[posisiTerpilih].Stok {
					posisiTerpilih = j
				}
			} else {
				if data[j].Stok > data[posisiTerpilih].Stok {
					posisiTerpilih = j
				}
			}
			j = j + 1
		}

		if posisiTerpilih != i {
			sementara := data[i]
			data[i] = data[posisiTerpilih]
			data[posisiTerpilih] = sementara
		}
		i = i + 1
	}
}

// insertionSortHarga mengurutkan barang berdasarkan harga.
// I.S. Array barang dan jumlah data tersedia.
// F.S. Data terurut berdasarkan harga sesuai pilihan ascending atau descending.
func insertionSortHarga(
	data *[MAX_DATA]Barang,
	jumlah int,
	ascending bool,
) {
	i := 1
	for i < jumlah {
		dataKunci := data[i]
		j := i - 1
		masihGeser := true

		for j >= 0 && masihGeser {
			if ascending {
				if data[j].Harga > dataKunci.Harga {
					data[j+1] = data[j]
					j = j - 1
				} else {
					masihGeser = false
				}
			} else {
				if data[j].Harga < dataKunci.Harga {
					data[j+1] = data[j]
					j = j - 1
				} else {
					masihGeser = false
				}
			}
		}

		data[j+1] = dataKunci
		i = i + 1
	}
}

// bacaString membaca input teks dari pengguna.
// I.S. Reader dan pesan input tersedia.
// F.S. Mengembalikan teks yang sudah dibersihkan dari spasi awal dan akhir.
func bacaString(
	reader *bufio.Reader,
	pesan string,
) string {
	fmt.Print(pesan)
	teks, salah := reader.ReadString('\n')
	teks = strings.TrimSpace(teks)

	if salah != nil && teks == "" {
		fmt.Println("Input tidak dapat dibaca.")
	}

	return teks
}

// bacaInt membaca input angka dari pengguna.
// I.S. Reader dan pesan input tersedia.
// F.S. Mengembalikan angka valid tanpa membuat program berhenti mendadak.
func bacaInt(
	reader *bufio.Reader,
	pesan string,
) int {
	valid := false
	hasil := 0

	for !valid {
		teks := bacaString(reader, pesan)
		angka, salah := strconv.Atoi(teks)
		if salah != nil {
			fmt.Println("Input harus berupa angka.")
		} else {
			hasil = angka
			valid = true
		}
	}

	return hasil
}

// cariPosisiSisipBarang mencari posisi penyisipan barang berdasarkan ID.
// I.S. Array barang terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan posisi agar data baru tetap terurut berdasarkan ID.
func cariPosisiSisipBarang(
	data [MAX_DATA]Barang,
	jumlah int,
	id string,
) int {
	posisi := 0
	sudahTepat := false

	for posisi < jumlah && !sudahTepat {
		if id < data[posisi].ID {
			sudahTepat = true
		} else {
			posisi = posisi + 1
		}
	}

	return posisi
}

// cariPosisiSisipPembeli mencari posisi penyisipan pembeli berdasarkan ID.
// I.S. Array pembeli terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan posisi agar data baru tetap terurut berdasarkan ID.
func cariPosisiSisipPembeli(
	data [MAX_DATA]Pembeli,
	jumlah int,
	id string,
) int {
	posisi := 0
	sudahTepat := false

	for posisi < jumlah && !sudahTepat {
		if id < data[posisi].ID {
			sudahTepat = true
		} else {
			posisi = posisi + 1
		}
	}

	return posisi
}

// cariPosisiSisipTransaksi mencari posisi penyisipan transaksi berdasarkan ID.
// I.S. Array transaksi terurut berdasarkan ID secara ascending.
// F.S. Mengembalikan posisi agar data baru tetap terurut berdasarkan ID.
func cariPosisiSisipTransaksi(
	data [MAX_DATA]Transaksi,
	jumlah int,
	id string,
) int {
	posisi := 0
	sudahTepat := false

	for posisi < jumlah && !sudahTepat {
		if id < data[posisi].ID {
			sudahTepat = true
		} else {
			posisi = posisi + 1
		}
	}

	return posisi
}

// barangDigunakanTransaksi memeriksa apakah barang pernah dipakai transaksi.
// I.S. Array transaksi, jumlah transaksi, dan ID barang tersedia.
// F.S. Mengembalikan true apabila barang pernah digunakan.
func barangDigunakanTransaksi(
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
	idBarang string,
) bool {
	digunakan := false
	i := 0

	for i < jumlahTransaksi && !digunakan {
		if dataTransaksi[i].IDBarang == idBarang {
			digunakan = true
		}
		i = i + 1
	}

	return digunakan
}

// pembeliDigunakanTransaksi memeriksa apakah pembeli pernah dipakai transaksi.
// I.S. Array transaksi, jumlah transaksi, dan ID pembeli tersedia.
// F.S. Mengembalikan true apabila pembeli pernah digunakan.
func pembeliDigunakanTransaksi(
	dataTransaksi [MAX_DATA]Transaksi,
	jumlahTransaksi int,
	idPembeli string,
) bool {
	digunakan := false
	i := 0

	for i < jumlahTransaksi && !digunakan {
		if dataTransaksi[i].IDPembeli == idPembeli {
			digunakan = true
		}
		i = i + 1
	}

	return digunakan
}

// salinDataBarang menyalin data barang utama ke array sementara.
// I.S. Array barang utama dan jumlah barang tersedia.
// F.S. Mengembalikan array baru berisi data barang yang sama.
func salinDataBarang(
	dataBarang [MAX_DATA]Barang,
	jumlahBarang int,
) [MAX_DATA]Barang {
	var dataSementara [MAX_DATA]Barang
	i := 0

	for i < jumlahBarang {
		dataSementara[i] = dataBarang[i]
		i = i + 1
	}

	return dataSementara
}
