// Materi
// jalankan baris ini nanti, tepat sebelum function selesai
// contoh = catatan "jangan lupa matikan lampu" yang otomatis dikerjakan
// saat keluar ruangan

package main

import "fmt"

func main() {
	fmt.Println("Mulai")
	defer fmt.Println("Selesai") // mencatat
	fmt.Println("Bekerja")
}
