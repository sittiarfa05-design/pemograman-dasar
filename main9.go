package main

import "fmt"

func main() {
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	a := 10

	ubah(a)
	fmt.Println("Tanpa pointer:", a)

	ubahPointer(&a)
	fmt.Println("Dengan pointer:", a)
}

// Fungsi dengan nilai biasa
func ubah(x int) {
	x = 100
}

// Fungsi menggunakan pointer
func ubahPointer(x *int) {
	*x = 100
}
