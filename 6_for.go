// Materi
// pekerjaan yang harus diulang
// hanya ada for saja

// Bentuk-1 for klasik
/*
package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Putaran ke-", i)
	}

	// awal, i := 1, mulai dari 1
	// kondisi, i <= 5, lanjut selama ini true
	// langkah, i++, tambah i sebanyak 1

	total := 0
	for i := 1; i <= 5; i++ {
		total += i // total = total + i
	}

	fmt.Println(total) // 15
}
*/

// Bentuk-2 hanya kondisi (seperti while di bahasa lain)
/*
package main

import "fmt"

func main() {
	n := 1
	for n < 100 {
		n = n * 2
	}
	fmt.Println(n) // 128
}
*/

// Bentuk-3 tanpa batas, dihentikan dengan break
// digunakan untuk server atau menunggu input
// break, berhenti total keluar dari perulangan
// continue, lewati sisa putaran ini, langsung ke putaran berikutnya
/*
package main

import "fmt"

func main() {
	for {
		fmt.Println("Jalan terusss....")
		break
	}

	for i := 1; i <= 5; i++ {
		if i == 3 {
			continue // lewati angka 3
		}
		fmt.Println(i)
	}
}
*/

// Latihan
package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}

	total := 0
	for i := 1; i <= 100; i++ {
		total += i // total = total + i
	}
	fmt.Println(total)

	// angka genap
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			continue
		}
		fmt.Println(i)
	}

	// atau
	for i := 2; i <= 10; i += 2 {
		fmt.Println(i)
	}

	for i := 1; i <= 6; i++ {
		if i == 4 {
			break
		}
		if i%2 == 0 { // ganjil
			continue
		}
		fmt.Println(i)
	}

	sum := 0
	for i := 1; i <= 4; i++ {
		sum += i * 2 // 2 + 4 + 6 + 8 = 20
	}
	fmt.Println(sum)

}
