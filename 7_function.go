// Materi
// resep yang ditulis sekali, lalu dipakai berkali kali
// resep punya nama,bahan masukan, dan hasil

/*
package main

// function tanpa hasil
func sapa(nama string) {
	fmt.Println("Halo:", nama)
}

func main() {
	sapa("Daus")  // Halo Daus
	sapa("Bisma") // Halo Bisma
}
*/

// function dengan hasil
// function yang menyebut tipe hasil kembalian wajib pakai return
/*
package main

import "fmt"

func tambah(a int, b int) int { // tipe hasil kembalian int
	return a + b
}

func main() {
	hasil := tambah(3, 5)
	fmt.Println(hasil) // 8
}
*/

// Latihan
// luas persegi panjang
/*
package main

import "fmt"

func luasPersegiPanjang(panjang, lebar int) int {
	return panjang * lebar
}

func main() {
	hasil := luasPersegiPanjang(5, 3)
	fmt.Println(hasil)
}
*/

// hitung total, satu resep dua pemanggilan
/*
package main

import "fmt"

func hitungTotal(harga int, jumlah int) int {
	return harga * jumlah
}

func main() {
	nilai1 := hitungTotal(50000, 3)
	nilai2 := hitungTotal(12000, 2)

	fmt.Println(nilai1)
	fmt.Println(nilai2)
}
*/

package main

import "fmt"

func hitung() {
	hasil := 10
	fmt.Println(hasil)
}

func main() {
	hitung()
}
