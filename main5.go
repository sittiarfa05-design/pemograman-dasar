package main

import "fmt"

func main() {
	var constanta = "belajar golang 5"
	fmt.Println("constanta:", constanta)
	const phi = 3.14
	const angka = 1
	fmt.Println("phi:", phi)
	fmt.Println("angka:", phi)
	//kyword ioata(untuk nilai berurutan)
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)
	fmt.Println("satu:", satu)
	fmt.Println("dua:", dua)
	fmt.Println("tiga:", tiga)
}
