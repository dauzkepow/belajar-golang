// Materi
// satu function boleh mengembalikan lebih dari satu nilai tipe hasil
// sudah melihat di strconv.Atoi mengembalikan hasil dan err

// contoh-1, dua hasil
/*
package main

import "fmt"

func bagiSisa(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	hasil, sisa := bagiSisa(17, 5)
	fmt.Println("Hasil:", hasil, "Sisa:", sisa)
}
*/

// contoh-2, hasil + error (pola paling umum di GO)
// banyak hal bisa gagal, membagi dengan nol, file tidak ada, input salah
// go tidak memakai try-catch
// function yang bisa gagal mengembalikan hasil dan error
/*
package main

import (
	"errors"
	"fmt"
)

func bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("Tidak bisa dibagi nol!")
	}
	return a / b, nil
}

func main() {
	hasil, err := bagi(10, 2)
	if err != nil {
		fmt.Println("Terjadi Error:", err)
	}
	fmt.Println("Hasil:", hasil)
}
*/

// Latihan
/*
package main

import "fmt"

func bagiSisa(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	hasil1, sisa1 := bagiSisa(17, 5)
	hasil2, _ := bagiSisa(20, 6)
	fmt.Println("Hasil1:", hasil1, "Sisa1:", sisa1)
	fmt.Println("Hasil2:", hasil2)
}
*/

/*
package main

import (
	"errors"
	"fmt"
)

func kategoriUmur(umur int) (string, error) {
	if umur < 0 {
		return "", errors.New("Umur tidak boleh negatif")
	} else if umur < 18 {
		return "Anak", nil
	} else {
		return "Dewasa", nil
	}
}

func main() {
	hasil1, err1 := kategoriUmur(20)
	hasil2, err2 := kategoriUmur(-5)

	if err1 != nil {
		fmt.Println("Terjadi Error:", err1)
	}

	if err2 != nil {
		fmt.Println("Terjadi Error:", err2)
	}

	fmt.Println("Hasil1:", hasil1)
	fmt.Println("Hasil2:", hasil2)
}
*/

/*
package main

import "fmt"

func ukuran() (int, int) {
	return 10, 20
}

func main() {
	lebar, tinggi := ukuran()
	fmt.Println(lebar, tinggi)
}
*/

package main

import "errors"

func selisih(a, b int) (int, error) {
	if b > a {
		return 0, errors.New("Hasil Negatif")
	} else {
		return a - b, nil
	}
}
