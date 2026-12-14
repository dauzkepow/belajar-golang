// Materi
// variabel = kotak label untuk simpan data
// tipe data = menentukan jenis isi kotak

/*
package main

import "fmt"

func main() {
	var nama string = "Daus" //cara lengkap
	var umur = 32            //tipe ditebak Go: int
	tinggi := 170.5          //cara singkat: float54 hanya di dalam {...}
	var sudahMenikah bool    //belum diisi: false

	umur = 25 //ubah isi kotak umur

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Menikah:", sudahMenikah)

	// Alur
	//	- empat kotak dibuat dari atas kebawah
	//	- isi umur diganti dari 32 ke 25
	//	- semuanya dicetak

	// Aturan
	//	- variabel yang dibuat tapi tidak digunakan membuat error
	//	- tipe variabel tidak bisa dirumah. umur = "dua enam" akan error


}
*/

// Latihan - profil produk desain
package main

import "fmt"

func main() {
	var namaProduk string = "Es Teh"
	var harga int = 3000
	rating := 4.8
	var statusTersedia bool

	fmt.Println("Produk:", namaProduk)
	fmt.Println("Harga:", harga)
	fmt.Println("Rating:", rating)
	fmt.Println("Status tersedia:", statusTersedia)

	harga = 10000

	fmt.Println("Produk:", namaProduk)
	fmt.Println("Harga:", harga)
	fmt.Println("Rating:", rating)
	fmt.Println("Status tersedia:", statusTersedia)
}
