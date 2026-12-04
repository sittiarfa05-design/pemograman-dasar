package main

import "fmt"

func main() {
	var controllow = "belajar golang 7"
	fmt.Println(controllow)
	//1. struktur kodisi: if,else if, else
	UAS := 85

	if UAS >= 90 {
		fmt.Println("Nilai A")
	} else if UAS >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	//2. Struktur pemilihan: switch
	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}
	// 3. struktur perulangan: for
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	for {
		fmt.Println("Terus jalan...")
		break // keluar dari loop
	} //tanpa kodisi

	bilangan := []int{1, 2, 3, 4}

	for index, value := range bilangan {
		fmt.Println(index, value)
	} //dengan range

}
