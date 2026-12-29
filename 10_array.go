// Materi
// deretan kotak bernomor dengan ukuran tetap, semua tipe yang sama
// jarang dipakai karena kaku

/*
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

	// menjelajahi array (index dan salinan isi kotak)
	for i, b := range buah {
		fmt.Println(i, b)
	}
}
*/

/*
// Hitung rata-rata
package main

import "fmt"

func main() {
	nilai := [4]int{80, 90, 70, 60}
	total := 0

	for _, n := range nilai {
		total += n // total = total + n
	}

	rata := float64(total) / float64(len(nilai))
	fmt.Println(total, rata)
}
*/

// Latihan
package main

import "fmt"

func main() {
	nilaiUjian := [5]int{70, 85, 90, 60, 75}
	total := 0

	for _, n := range nilaiUjian {
		total = total + n
	}

	rata := float64(total) / float64(len(nilaiUjian))
	fmt.Println(total, rata)

	// cari nilai tertinggi
	nilaiTertinggi := nilaiUjian[0] // variable penampung diawali elemen pertama

	for _, m := range nilaiUjian {
		// jika nilai yang sedang dicek lebih besar dari nilaiTertinggi saat ini, maka nilai penampung tersebut akan diperbaharui dengan nilai baru
		if m > nilaiTertinggi {
			nilaiTertinggi = m
		}
	}

	fmt.Println("Nilai tertinggi adalah :", nilaiTertinggi)

}
