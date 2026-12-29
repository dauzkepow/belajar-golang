// Materi
// Map adalah "Kamus"
// setiap isi punya "kunci (key)" dan "nilai (value)"
// dan kamu mencari nilai lewat kuncinya

// Membuat dan mamakai map
package main

import "fmt"

func main() {
	umur := map[string]int{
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
}
