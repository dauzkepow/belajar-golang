// Materi
// deretan kotak bernomor dengan ukuran tetap, semua tipe yang sama

// Membuat array
package main

import "fmt"

func main() {
	var nilai [3]int                             // tiga kotak tipe int, isinya 0 semua
	buah := [3]string{"apel", "jeruk", "mangga"} // langsung diisi

	nilai[0] = 80
	nilai[2] = 95

	fmt.Println(nilai)
	fmt.Println(buah)
	fmt.Println(buah[1], len(buah))
}
