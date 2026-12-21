// Materi
// jalankan baris ini nanti, tepat sebelum function selesai
// contoh = catatan "jangan lupa matikan lampu" yang otomatis dikerjakan
// saat keluar ruangan
// digunakan untuk menutup file,menutup koneksi database,lepas kunci
// defer jalan setelah operasi di dalam function selesai
// defer: yang terakhir dicatat, yang pertama jalan

/*
package main

import "fmt"

func main() {
	fmt.Println("Mulai")
	defer fmt.Println("Selesai") // mencatat
	fmt.Println("Bekerja")
}
*/

/*
// Kegunaan utama: pembersihan yang pasti jalan
package main

import "fmt"

func proses(n int) {
	defer fmt.Println("bersih-bersih")

	if n < 0 {
		fmt.Println("n negatif!")
		return // hentikan baris bawahnya
	}

	fmt.Println("n valid")
}

func main() {
	// proses(-1)
	proses(5)

}
*/

// Latihan
/*
package main

import "fmt"

func main() {
	fmt.Println("A")
	defer fmt.Println("B")
	defer fmt.Println("C")
	fmt.Println("D")
}
*/

// latihan-2
package main

import "fmt"

func cetakLaporan(judul string) {
	defer fmt.Println("Laporan ditutup")

	if judul == "" {
		fmt.Println("Judul Kosong")
		return
	}

	fmt.Println("Laporan:", judul)
}

func main() {
	// cetakLaporan("Penjualan")
	cetakLaporan("")
}
