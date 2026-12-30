// ==================== Core Go ====================

// Mengubah variabel asli
// lokasi alamat variabel di memory
// memori -> rumah -> variabel

/*
Dua simbol
Simbol		Dibaca					Artinya
&x			"alamat dari x"			Mengambil alamat variable x
*p			"isi yang ditunjuk p"	Membaca atau mengubah nilai di alamat itu

Tipe pointer ditulis dengan * di depan tipenya: *int artinya "alamat dari sebuah int".
*/

// Contoh
package main

import "fmt"

func main() {
	x := 10
	p := &x // p berisi alamat x

	fmt.Println(x)  // 10
	fmt.Println(*p) // 10, isi yang ditunjuk p

	*p = 20        // ubah isi di alamat itu
	fmt.Println(x) // 20

}
