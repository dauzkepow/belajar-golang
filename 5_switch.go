// Materi
// switch ibarat papan petunjuk: nilainya dilihat sekali, lalu langsung diarahkan ke pintu yang cocok
// dipakai saat satu nilai dengan banyak kemungkinan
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

/*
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
*/

// Latihan
package main

import "fmt"

func main() {
	suhu := 30

	switch {
	case suhu >= 35:
		fmt.Println("Panas Sekali")
	case suhu >= 25:
		fmt.Println("Hangat")
	default:
		fmt.Println("Sejuk")
	}

	x := 2
	switch x {
	case 1:
		fmt.Println("Satu")
	case 2:
		fmt.Println("Dua")
	case 3:
		fmt.Println("Tiga")
	}

	bulan := 4

	switch bulan {
	case 1, 3: // lengkapi daftar bulan yang 31 hari
		fmt.Println("31 hari")
	case 4: // lengkapi daftar bulan yang 30 hari
		fmt.Println("30 hari")
	// tambahkan case untuk 28 hari
	default:
		fmt.Println("Bulan tidak valid")
	}

}
