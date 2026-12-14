// Materi
// switch ibarat papan petunjuk: nilainya dilihat sekali, lalu langsung diarahkan ke pintu yang cocok
// dipakai saat satu nilai dibandingkan dengan banyak kemungkinan
// tanpa break
// sama dengan rangkaian if / else yang lebih rapi
// kode diperiksa dari atas yang pertama cocok dijalankan

/*
package main

import "fmt"

func main() {
	hari := "Sabtu" // hari dilihat sekali lalu dicocokan dengan tiap case

	switch hari {
	case "Senin":
		fmt.Println("Awal Pekan")
	case "Sabtu", "Minggu": // satu case punyak banyak nilai, salah satunya cocok
		fmt.Println("Libur")
	default: // jalan kalau tidak ada case yang cocok, di akhir
		fmt.Println("Hari Kerja")
	}
}
*/

// Switch tanpa Nilai, switch kosong
// jika kondisinya berupa rentang atau perbandingan

package main

import "fmt"

func main() {
	nilai := 85

	switch {
	case nilai >= 80:
		fmt.Println("A")
	case nilai >= 60:
		fmt.Println("B")
	default:
		fmt.Println("C")
	}
}
