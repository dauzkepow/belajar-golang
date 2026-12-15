// Pemilihan jalan
// kalau begini lakukan A, kalau tidak lakukan B
// persimpangan jalan dengan rambu
// if terpisah, jika semua kondisi benar maka jalankan kodenya di dalam {...}
// else if, satu blok yang jalan
// digunakan untuk kondisi yang berbeda-beda atau rentang yang rumit

// Operator Pembanding
// hasilnya selalu bool (true atau false)
/*
	==     sama dengan
	!=     tidak sama dengan
	> <    lebih besar, lebih kecil
	>=, <= lebih besar atau sama, lebih kecil atau sama
	=      untuk mengisi nilai ke variable
*/

/*
package main

import "fmt"

func main() {
	nilai := 75

	if nilai >= 80 {
		fmt.Println("Lulus dengan baik")
	} else if nilai >= 60 {
		fmt.Println("Lulus")
	} else {
		fmt.Println("tidak Lulus!")
	}
}
*/

// Menggabungkan Kondisi
/*

Operator	Arti								Contoh
&&			dan: keduanya harus benar			umur >= 17 && punyaKTP
||			atau: salah satu benar sudah cukup	hari == "Sabtu" || hari == "Minggu"
!			kebalikan							!sudahLogin

*/

// Latihan - program penentu tarif tiket
package main

import "fmt"

func main() {
	var umur int = 4
	var punyaKartuPelajar bool = true

	if umur < 5 {
		fmt.Println("Gratis")
	} else if umur <= 12 {
		fmt.Println("Tarif Anak")
	} else if umur <= 17 && punyaKartuPelajar {
		fmt.Println("Tarif Pelajar")
	} else {
		fmt.Println("Tarif Umum")
	}

	skor := 90
	if skor >= 60 {
		fmt.Println("Lulus")
	} else if skor >= 80 {
		fmt.Println("Sangat baik")
	}

	login := false
	ok := !login

	fmt.Println(ok)

	n := 4
	if n%2 == 0 {
		fmt.Println("Genap")
	}
}
