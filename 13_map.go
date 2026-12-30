// Materi
// Map adalah "Kamus"
// setiap isi punya "kunci (key)" dan "nilai (value)"
// dan kamu mencari nilai lewat kuncinya
// dibagi, bukan disalin sama seperti slice

/*
// Membuat dan mamakai map
package main

import "fmt"

func main() {
	umur := map[string]int{ // map kunci string dan nilai int
		"Ani":  20,
		"Budi": 25,
	}

	umur["Citra"] = 22 // tambah data baru
	umur["Ani"] = 21   // ubah data yang sudah ada

	fmt.Println(umur)         // tampilkan semua data di dalam map umur
	fmt.Println(umur["Budi"]) // hanya cetak umur Budi
	fmt.Println(len(umur))    // jumlah pasangan di dalam map umur

	delete(umur, "Budi") // hapus
	fmt.Println(umur)    // cetak setelah Budi dihapus

	// Cek apakah kunci ada
	// nilai kedua (ada) bertipe bool, true kalau kunci ditemukan
	nilai, ada := umur["Dedi"]
	fmt.Println(nilai, ada) // 0 false

	// Cek kunci dengan pola if
	if n, ada := umur["Ani"]; ada {
		fmt.Println("Umur Ani:", n) // Umur Ani: 21
	} else {
		fmt.Println("Ani Tidak ditemukan")
	}

	// Perulangan dengan range map member kunci dan nilai, urutan bisa acak
	for nama, u := range umur {
		fmt.Println(nama, u)
	}
}
*/

/*
// Menghitung kemunculan
// yang perlu dilakukan jika urutan penting
package main

import "fmt"

func main() {
	buah := []string{"apel", "jeruk", "apel"}
	hitung := map[string]int{} // mulai kosong

	for _, b := range buah { // gunakan for untuk memasukkan slice ke map
		hitung[b]++
	}
	// tampilkan buah serta jumlahnya
	fmt.Println(hitung) // map[apel:2 jeruk:1]
}
*/

/*
// map kosong
package main

import "fmt"

func main() {
	m := map[string]int{}
	m["a"] = 1

	fmt.Println(m)
}
*/

/*
// Latihan
package main

import "fmt"

func main() {
	// Latihan-1
	harga := map[string]int{
		"kopi": 15000,
		"teh":  8000,
		"roti": 12000,
	}

	fmt.Println(harga["teh"])
	harga["Susu"] = 10000
	delete(harga, "roti")
	fmt.Println(harga, len(harga))

	// Latihan-2
	// Cek keberadaan kunci dengan pola if
	if h, ada := harga["roti"]; ada {
		fmt.Println("Harga Roti:", h)
	} else {
		fmt.Println("Roti Tidak ditemukan")
	}

	if h1, ada := harga["Susu"]; ada {
		fmt.Println("Harga Susu:", h1)
	} else {
		fmt.Println("Susu Tidak ditemukan!")
	}

	// Latihan-3 hitung kemunculan
	buah := []string{"apel", "jeruk", "apel", "mangga", "jeruk", "apel"}
	hitung := map[string]int{}

	for _, b := range buah {
		hitung[b]++
	}

	fmt.Println(hitung)

	// Latihan-4
	stok := map[string]bool{}
	stok["kopi"] = true
	fmt.Println(stok) // map[kopi:true]
}
*/

// Kuis
package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2}
	fmt.Println(m["c"], len(m))

	m := map[string]int{"x": 5}
	v, ok := m["y"]
	fmt.Println(v, ok)
}

//
//
//
// ============= BASIC GOLANG SELESAI =============
