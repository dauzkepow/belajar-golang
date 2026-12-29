// Materi
// deretan kotak bernomor yang bisa bertambah panjang
// tidak seperti array yang ukurannya kaku
// sering dipakai untuk development

/*
Perbedaan penulisan :
array := [3]int{10, 20, 30}   // ada angka di dalam [ ]  -> array, ukuran tetap
slice := []int{10, 20, 30}    // kosong di dalam [ ]     -> slice, ukuran fleksibel
*/

/*
// membuat dan menambah isi
package main

import "fmt"

func main() {
	angka := []int{10, 20, 30}
	fmt.Println(angka, len(angka))

	angka = append(angka, 40) // harus ditampung di variable sebelumnya
	angka = append(angka, 50, 60)

	fmt.Println(angka, len(angka))
}
*/

// Slice kosong dan mengisinya lewat perulangan
// paling sering dipakai untuk mengumpulkan hasil
/*
package main

import "fmt"

func main() {
	var kuadrat []int // slice kosong, panjang 0

	for i := 1; i <= 5; i++ {
		kuadrat = append(kuadrat, i*i) // 1x1, 2x2, ...
	}

	fmt.Println(kuadrat, len(kuadrat)) // [1 4 9 16 25] 5
}
*/

// Latihan
/*
package main

import "fmt"

func main() {
	var nama []string

	nama = append(nama, "Ani", "Budi", "Citra")

	fmt.Println(nama, len(nama))

	for i, n := range nama {
		fmt.Println(i, n)
	}
}
*/

// kumpulkan bilangan genap
package main

import "fmt"

func main() {
	var genap []int

	for i := 1; i <= 20; i++ {
		if i%2 == 0 {
			genap = append(genap, i)
		}
	}

	fmt.Println(genap, len(genap))
}
