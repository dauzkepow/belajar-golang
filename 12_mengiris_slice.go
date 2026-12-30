// Materi
// mengiris = mengambil sebagian slice
// mencari data lewat nomor urut
// dan bisa beberapa slice berbagi isi yang sama

/*
Mengiris dengan format variable[awal:akhir]
ambil index a sampai sebelum index b, awal ikut akhir tidak ikut

nums := []int{10, 20, 30, 40, 50}

fmt.Println(nums[1:4]) // [20 30 40]
fmt.Println(nums[:2])  // [10 20]
fmt.Println(nums[2:])  // [30 40 50]
fmt.Println(nums[:])   // [10 20 30 40 50]

*/

/*
// Irisan tidak menyalin, ia berbagi isi
package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3] // [2,3]

	b[0] = 99

	fmt.Println(a) // [1 99 3 4 5]
	fmt.Println(b) // [99 3]

	x := []int{1, 2, 3}
	y := x
	y[0] = 100

	fmt.Println(x, y)

}
*/

/*
// Kapasitas ( cap )
// berapa banyak elemen yang muat dari awal jendela sampai ujung data di belakangnya
package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]
	fmt.Println(len(b), cap(b))
	// b melihat 2 elemen, tapi masih ada ruang sampai ujung data elemen (2,3,4,5) jadi cap = 4

	b = append(b, 100)
	fmt.Println(a) // [1 2 3 100 5] -> a[3] ikut tertimpa
}

// slice yang diiris dari slice lain tidak aman diubah atau di append kalau slice aslinya masih dipakai
*/

/*
// Membuat salinan yang benar-benar terpisah
package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	c := make([]int, len(a)) // wadah baru, panjang 3, isi nol semua
	copy(c, a)               // salin isi a ke c, tujuan dulu sumber kemudian

	c[0] = 0          // karena wadahnya beda, ubah c tidak menyentuh a
	fmt.Println(a, c) // [1 2 3] [0 2 3]
}
*/

// Latihan
package main

import "fmt"

func main() {
	/*
		// Latihan-1
		nums := []int{10, 20, 30, 40, 50, 60}

		fmt.Println(nums[2:5])      // [30 40 50]
		fmt.Println(nums[:3])       // [10 20 30]
		fmt.Println(nums[4:])       // [50 60]
		fmt.Println(len(nums[1:4])) // 3

		// Latihan-2
		a := []int{1, 2, 3, 4}
		b := a[:2] // 1,2
		b[1] = 50
		fmt.Println(a, b) // [1, 50, 3, 4] [1, 50]
		// irisan slice tidak menyalin, tapi berbagi isi jika nilai variabel a berubah maka variabel b juga berubah


		// Latihan-3
		a := []int{1, 2, 3}
		c := make([]int, len(a))

		copy(c, a)

		c[0] = 0

		fmt.Println(a, c) // [1 2 3] [0 2 3]


		// Latihan-4
		x := []int{1, 2, 3}
		y := x
		y[0] = 100
		fmt.Println(x, y) // [100 2 3] [100 2 3]
	*/

	a := []int{1, 2, 3}
	b := append(a[:1], 99)
	fmt.Println(a, b) // [1 99 3] [1 99]
}
