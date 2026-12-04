package main

import "fmt"

func main() {
	var tipedata = "belajar golang 3"
	fmt.Println(tipedata)
	//tipe data
	var nama string = "arfa"
	fmt.Println("nama:", nama)

	var usia int = 19
	fmt.Println("usia:", usia)

	var tinggi float32 = 152.8
	fmt.Println("tinggi:", tinggi)

	var sudah bool = true
	fmt.Println(sudah)
	//deklarasi tanpa tipe
	nama = "arfa belajar"
	umur := 19
	tinggi = 154.3
	lulus := true

	fmt.Println("nama", nama)
	fmt.Println("umur", umur)
	fmt.Println("tinggi", tinggi)
	fmt.Println(lulus)
	//konversi tipe data
	var x float64 = 10.45
	var y int = int(x)
	fmt.Println("x", x)
	fmt.Println("y", y)
}
