package main

import "fmt"

func main() {
	var operator = "belajar golang 6"
	fmt.Println(operator)
	//operator aritmatika
	angka1 := 10
	angka2 := 3
	fmt.Println(angka1 + angka2) // Output: 13
	fmt.Println(angka1 % angka2) // Output: 1
	//operator perbandingan
	nilai1 := 5
	nilai2 := 9
	fmt.Println(nilai1 < nilai2)
	fmt.Println(nilai1 == nilai2)
	//operator logika
	kondisi1 := true
	kondisi2 := false
	fmt.Println(kondisi1 && kondisi2)
	fmt.Println(kondisi1 || kondisi2)
	fmt.Println(!kondisi1)
}
