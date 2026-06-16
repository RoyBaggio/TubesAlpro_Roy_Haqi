package main

import "fmt"

const MAX = 100

type Team struct {
	Nama    string
	Point   int
	Tanggal int
}

var data [MAX]Team
var n int

func garis() {
	fmt.Println("---------------------------------------------------")
}

func tambahTeam() {
	var valid bool
	var err error

	if n < MAX {

		garis()
		fmt.Println("TAMBAH DATA TIM")
		garis()

		fmt.Print("Nama Tim              : ")
		fmt.Scan(&data[n].Nama)

		valid = false

		for !valid {

			fmt.Print("Match Point           : ")

			_, err = fmt.Scan(&data[n].Point)

			if err == nil {

				valid = true

			} else {

				fmt.Println("Input harus berupa angka!")
				fmt.Scanln()
			}
		}

		valid = false

		for !valid {

			fmt.Print("Tanggal (yyyymmdd)    : ")

			_, err = fmt.Scan(&data[n].Tanggal)

			if err == nil {

				valid = true

			} else {

				fmt.Println("Input harus berupa angka!")
				fmt.Scanln()
			}
		}

		n++

		fmt.Println()
		fmt.Println("Data berhasil ditambahkan.")
	}
}

func kembaliMenu() {
	var pilih int

	fmt.Println()
	fmt.Println("======================================================")
	fmt.Println("1. Kembali ke Menu Utama")
	fmt.Println("======================================================")

	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)
}

func tampilData() {
	var i int

	garis()
	fmt.Println("STANDINGS TOURNAMENT")
	garis()

	if n == 0 {

		fmt.Println("Belum ada data.")

	} else {

		fmt.Printf("%-5s %-20s %-10s %-12s\n",
			"No", "Nama Tim", "Point", "Tanggal")

		garis()

		for i = 0; i < n; i++ {

			fmt.Printf("%-5d %-20s %-10d %-12d\n",
				i+1,
				data[i].Nama,
				data[i].Point,
				data[i].Tanggal)
		}
	}

	garis()

	kembaliMenu()
}

func ubahTeam() {
	var nama string
	var i int
	var ketemu bool

	ketemu = false

	garis()
	fmt.Println("UBAH DATA TIM")
	garis()

	fmt.Print("Masukkan Nama Tim (0 untuk batal) : ")
	fmt.Scan(&nama)

	if nama == "0" {
		fmt.Println("Perubahan dibatalkan.")
		return
	}

	for i = 0; i < n; i++ {

		if data[i].Nama == nama {

			ketemu = true

			fmt.Print("Nama Baru         : ")
			fmt.Scan(&data[i].Nama)

			fmt.Print("Point Baru        : ")
			fmt.Scan(&data[i].Point)

			fmt.Print("Tanggal Baru      : ")
			fmt.Scan(&data[i].Tanggal)
		}
	}

	if ketemu {
		fmt.Println("Data berhasil diubah.")
	} else {
		fmt.Println("Data tidak ditemukan.")
	}
}

func hapusTeam() {
	var nama string
	var i, j int
	var idx int

	idx = -1

	garis()
	fmt.Println("HAPUS DATA TIM")
	garis()

	fmt.Print("Masukkan Nama Tim (0 untuk batal) : ")
	fmt.Scan(&nama)

	if nama == "0" {
		fmt.Println("Penghapusan dibatalkan.")
		return
	}

	for i = 0; i < n; i++ {

		if data[i].Nama == nama {
			idx = i
		}
	}

	if idx == -1 {

		fmt.Println("Data tidak ditemukan.")

	} else {

		fmt.Println()
		fmt.Println("Data yang akan dihapus:")
		fmt.Println("Nama    :", data[idx].Nama)
		fmt.Println("Point   :", data[idx].Point)
		fmt.Println("Tanggal :", data[idx].Tanggal)

		var konfirmasi string

		fmt.Print("Yakin hapus? (Y/T) : ")
		fmt.Scan(&konfirmasi)

		if konfirmasi == "Y" || konfirmasi == "y" {

			for j = idx; j < n-1; j++ {
				data[j] = data[j+1]
			}

			n--

			fmt.Println("Data berhasil dihapus.")

		} else {

			fmt.Println("Penghapusan dibatalkan.")
		}
	}
}

func sequentialSearch() {
	var nama string
	var i int
	var ketemu bool

	ketemu = false

	garis()
	fmt.Println("SEQUENTIAL SEARCH (NAMA TIM)")
	garis()

	fmt.Print("Masukkan Nama Tim : ")
	fmt.Scan(&nama)

	for i = 0; i < n; i++ {

		if data[i].Nama == nama {

			ketemu = true

			fmt.Println()
			fmt.Println("Data ditemukan")
			fmt.Println("Nama     :", data[i].Nama)
			fmt.Println("Point    :", data[i].Point)
			fmt.Println("Tanggal  :", data[i].Tanggal)
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func sortPointAsc() {
	var i, j, min int
	var temp Team

	for i = 0; i < n-1; i++ {

		min = i

		for j = i + 1; j < n; j++ {

			if data[j].Point < data[min].Point {
				min = j
			}
		}

		temp = data[i]
		data[i] = data[min]
		data[min] = temp
	}
}

func binarySearch() {
	var pointCari int
	var kiri, kanan, tengah int
	var ketemu bool
	var langkah int

	sortPointAsc()

	garis()
	fmt.Println("BINARY SEARCH (MATCH POINT)")
	garis()

	fmt.Print("Masukkan Point : ")
	fmt.Scan(&pointCari)

	kiri = 0
	kanan = n - 1
	ketemu = false
	langkah = 0

	for kiri <= kanan && !ketemu {

		langkah++

		tengah = (kiri + kanan) / 2

		if data[tengah].Point == pointCari {

			ketemu = true

		} else if pointCari < data[tengah].Point {

			kanan = tengah - 1

		} else {

			kiri = tengah + 1
		}
	}

	if ketemu {

		fmt.Println()
		fmt.Println("Data ditemukan")
		fmt.Println("Nama     :", data[tengah].Nama)
		fmt.Println("Point    :", data[tengah].Point)
		fmt.Println("Tanggal  :", data[tengah].Tanggal)
		fmt.Println("Iterasi  :", langkah)

	} else {

		fmt.Println("Data tidak ditemukan.")
	}
}

func selectionSortPoint() {
	var i, j, max int
	var temp Team

	for i = 0; i < n-1; i++ {

		max = i

		for j = i + 1; j < n; j++ {

			if data[j].Point > data[max].Point {
				max = j
			}
		}

		temp = data[i]
		data[i] = data[max]
		data[max] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan Point.")
}

func insertionSortTanggal() {
	var i, j int
	var temp Team

	for i = 1; i < n; i++ {

		temp = data[i]
		j = i - 1

		for j >= 0 && data[j].Tanggal > temp.Tanggal {

			data[j+1] = data[j]
			j--
		}

		data[j+1] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan Tanggal.")
}

func main() {

	var pilih int
	var jalan bool

	jalan = true

	for jalan {

		fmt.Println()
		garis()
		fmt.Println("      TOURNAMENT STANDINGS MANAGER")
		garis()
		fmt.Println("1. Tambah Tim")
		fmt.Println("2. Ubah Tim")
		fmt.Println("3. Hapus Tim")
		fmt.Println("4. Tampilkan Data")
		fmt.Println("5. Sequential Search (Nama)")
		fmt.Println("6. Binary Search (Point)")
		fmt.Println("7. Selection Sort (Point)")
		fmt.Println("8. Insertion Sort (Tanggal)")
		fmt.Println("9. Keluar")
		garis()

		fmt.Print("Pilih Menu : ")
		fmt.Scan(&pilih)

		switch pilih {

		case 1:
			tambahTeam()

		case 2:
			ubahTeam()

		case 3:
			hapusTeam()

		case 4:
			tampilData()

		case 5:
			sequentialSearch()

		case 6:
			binarySearch()

		case 7:
			selectionSortPoint()

		case 8:
			insertionSortTanggal()

		case 9:
			jalan = false

		default:
			fmt.Println("Menu tidak tersedia.")
		}
	}

	fmt.Println()
	fmt.Println("Terima kasih telah menggunakan program ini.")
}
