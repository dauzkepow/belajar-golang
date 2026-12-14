// Materi
// konstanta = kotak yang digembok
// nilai penting hanya ditulis satu kali, jika berubah cukup edit satu baris tanpa cari ke sluruh kode

/*
package main

import "fmt"

func main() {
	const pajak = 0.11
	const namaToko = "Toko Bisma"

	harga := 100000.0
	total := harga + harga*pajak

	fmt.Println(namaToko) //Toko Bisma
	fmt.Println("Total:", total) //Total: 111000

}
*/

// Konversi Tipe
// sintaks = namaTipe(nilai)
// dua tipe berbeda tidak boleh dicampur otomatis
// harus sama tipe datanya sebelum diproses
// ubah desimal ke bulat itu memotong bukan membulatkan 9.99 menjadi 9

/*
package main

import "fmt"

func main() {
	jumlah := 3        //int
	hargaSatuan := 2.5 //float64

	//total := jumlah * hargaSatuan // ERROR: int dan float64 berbeda
	total := float64(jumlah) * hargaSatuan

	fmt.Println("Total:", total)
}
*/

// Konversi angka ke Text
// string(65) bukan menghasilkan "65" tapi karakter dengan kode 65 yaitu "A"
// pakai strconv

/*
package main

import (
	"fmt"
	"strconv"
)

func main() {
	umur := 25
	teks := strconv.Itoa(umur) // int ke string

	fmt.Println("Umur saya " + teks)

	angka, err := strconv.Atoi("123") // string ke int
	fmt.Println(angka, err)
	// jika teksnya bukan angka maka muncul pesan kesalahan (err)
	// jika sesuai int maka nilainya masuk ke (angka)
}
*/

// Latihan - program kasir
/*
package main

import "fmt"

func main() {
	const diskon = 0.1
	const namaToko = "Toko Bisma"
	var harga int = 50000
	var jumlah int = 3

	totalHarga := harga * jumlah
	total := float64(totalHarga) - float64(totalHarga)*diskon

	fmt.Println("Nama Toko:", namaToko)
	fmt.Println("Total Harga:", totalHarga)
	fmt.Println("Total Harga setelah diskon:", total)

}
*/

package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := 10
	f := float64(n) / 4
	fmt.Println(f)
	fmt.Println(n)

	umur := 30
	fmt.Println("Saya berumur", umur, "tahun")

	angka, err := strconv.Atoi("abc")
	fmt.Println(angka) // 0, zero value
	fmt.Println(err != nil)
	// apakah err tidak kosong? (pesan error yang terjadi)
	// jika ada kesalahan maka pesan error terisi atau true
	// jika tidak ada kesalahan maka tampilkan false
}
