package main

import "fmt"

func main() {
	angka := [3]int{10, 20, 30} // array
	fmt.Println(angka[1])       // outputnya 20

	angkaslice := []int{10, 20, 30} //slice
	fmt.Println(angkaslice[0])      // Output: 10
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]  // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println(slice) // [2 3 4]

	nilai := map[string]int{ //map
		"Andi": 90,
		"Budi": 85,
	}

	fmt.Println(nilai["Andi"]) // Output: 90
	val, ok := nilai["Dina"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}

}
