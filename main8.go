package main

import "fmt"

func main() {
	sapalatihan()
	tambah(5, 9)
	hasil := kali(3, 4)
	fmt.Println(hasil) // Output: 12

}
func sapalatihan() {
	fmt.Println("halo dari fungsi!")

}
func tambah(a int, b int) {
	fmt.Println("Hasil:", a+b) //fungsi dengan prameter

}
func kali(a, b int) int {
	return a * b
}
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}
